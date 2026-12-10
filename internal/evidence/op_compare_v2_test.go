package evidence_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/adapter"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/domain"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/evidence"
)

func sampleOpsProjection(seq uint32) *adapter.OperationSemanticProjection {
	innerFail := "txFAILED"
	return &adapter.OperationSemanticProjection{
		ProjectionVersion: adapter.OperationProjectionVersion,
		XDRType:           adapter.InputFormatLedgerCloseMeta,
		OuterVariant:      1,
		Ledger: adapter.LedgerProjection{
			Sequence:           seq,
			ProtocolVersion:    22,
			CloseTimeUnix:      1700000000,
			LedgerHash:         strings.Repeat("11", 32),
			PreviousLedgerHash: strings.Repeat("22", 32),
		},
		TxSetSummary: adapter.TxSetSummaryProjection{
			EnvelopeCount: 2,
			EnvelopeTypeCounts: adapter.EnvelopeTypeCounts{
				TxV0:    0,
				Tx:      1,
				FeeBump: 1,
			},
			MuxedSourceCount: 2,
			OpTypeCounts: map[string]uint32{
				"PAYMENT": 2,
			},
		},
		TxProcessing: []adapter.OperationTxProcessingEntry{
			{
				TxHash:            strings.Repeat("aa", 32),
				TxResultCode:      "txSUCCESS",
				HasInnerResult:    false,
				InnerTxResultCode: nil,
				TxMetaVersion:     4,
				OpMetaCount:       1,
				OpResultCodes:     []string{"opINNER:PAYMENT_RESULT:0"},
			},
			{
				TxHash:            strings.Repeat("bb", 32),
				TxResultCode:      "txFEE_BUMP_INNER_FAILED",
				HasInnerResult:    true,
				InnerTxResultCode: &innerFail,
				TxMetaVersion:     3,
				OpMetaCount:       0,
				OpResultCodes:     []string{"opBAD_AUTH"},
			},
		},
	}
}

func TestCompareOperationProjectionsMulti_AgreementDisagreementsAndBounds(t *testing.T) {
	t.Run("three_way_match_and_deterministic_repeat", func(t *testing.T) {
		inputs := []evidence.AdapterOperationProjectionInput{
			{AdapterID: "go-ingest", Projection: sampleOpsProjection(100)},
			{AdapterID: "js-xdr", Projection: sampleOpsProjection(100)},
			{AdapterID: "rust-xdr", Projection: sampleOpsProjection(100)},
		}
		status1, fields1, diffs1, err := evidence.CompareOperationProjectionsMulti(inputs)
		if err != nil {
			t.Fatalf("CompareOperationProjectionsMulti: %v", err)
		}
		if status1 != evidence.ComparisonStatusMatch || len(diffs1) != 0 {
			t.Fatalf("expected match with 0 diffs, got status=%q diffs=%d", status1, len(diffs1))
		}
		status2, fields2, diffs2, err := evidence.CompareOperationProjectionsMulti(inputs)
		if err != nil {
			t.Fatalf("CompareOperationProjectionsMulti repeat: %v", err)
		}
		b1, _ := json.Marshal(fields1)
		b2, _ := json.Marshal(fields2)
		if status1 != status2 || !bytes.Equal(b1, b2) || len(diffs2) != 0 {
			t.Fatalf("comparison output not deterministic")
		}
	})

	t.Run("isolated_nested_disagreements_and_multiple_groups", func(t *testing.T) {
		pGo := sampleOpsProjection(100)
		pJS := sampleOpsProjection(100)
		pRust := sampleOpsProjection(100)
		pExtra := sampleOpsProjection(100)

		pJS.Ledger.ProtocolVersion = 21
		pJS.TxSetSummary.MuxedSourceCount = 5
		pJS.TxSetSummary.OpTypeCounts["CREATE_ACCOUNT"] = 1
		pRust.TxProcessing[0].OpMetaCount = 9
		pExtra.TxProcessing[1].OpResultCodes = []string{"opNO_ACCOUNT"}

		inputs := []evidence.AdapterOperationProjectionInput{
			{AdapterID: "go-ingest", Projection: pGo},
			{AdapterID: "js-xdr", Projection: pJS},
			{AdapterID: "rust-xdr", Projection: pRust},
			{AdapterID: "alt-sdk", Projection: pExtra},
		}
		status, _, diffs, err := evidence.CompareOperationProjectionsMulti(inputs)
		if err != nil {
			t.Fatalf("CompareOperationProjectionsMulti: %v", err)
		}
		if status != evidence.ComparisonStatusMismatch {
			t.Fatalf("expected mismatch, got %q", status)
		}
		if len(diffs) != 5 {
			t.Fatalf("expected 5 discrepancies, got %d: %+v", len(diffs), diffs)
		}
		gotPaths := map[string]bool{}
		for _, d := range diffs {
			gotPaths[d.Path] = true
		}
		for _, want := range []string{
			"$.ledger.protocol_version",
			"$.tx_set_summary.muxed_source_count",
			"$.tx_set_summary.op_type_counts.CREATE_ACCOUNT",
			"$.tx_processing[0].op_meta_count",
			"$.tx_processing[1].op_result_codes[0]",
		} {
			if !gotPaths[want] {
				t.Fatalf("missing expected discrepancy path %q in %+v", want, diffs)
			}
		}
	})

	t.Run("preserves_tx_processing_and_op_result_order", func(t *testing.T) {
		p1 := sampleOpsProjection(100)
		p2 := sampleOpsProjection(100)
		p2.TxProcessing[0], p2.TxProcessing[1] = p2.TxProcessing[1], p2.TxProcessing[0]

		status, _, diffs, err := evidence.CompareOperationProjectionsMulti([]evidence.AdapterOperationProjectionInput{
			{AdapterID: "go-ingest", Projection: p1},
			{AdapterID: "js-xdr", Projection: p2},
		})
		if err != nil {
			t.Fatalf("CompareOperationProjectionsMulti: %v", err)
		}
		if status != evidence.ComparisonStatusMismatch || len(diffs) == 0 {
			t.Fatalf("expected mismatch when tx_processing order differs, got status=%q", status)
		}
	})

	t.Run("nil_projection_returns_inconclusive", func(t *testing.T) {
		status, fields, diffs, err := evidence.CompareOperationProjectionsMulti([]evidence.AdapterOperationProjectionInput{
			{AdapterID: "go-ingest", Projection: sampleOpsProjection(100)},
			{AdapterID: "js-xdr", Projection: nil},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if status != evidence.ComparisonStatusInconclusive || len(fields) != 1 || fields[0].Status != evidence.FieldUnavailable || len(diffs) != 0 {
			t.Fatalf("unexpected inconclusive result: status=%q fields=%+v diffs=%+v", status, fields, diffs)
		}
	})

	t.Run("rejects_duplicate_and_out_of_bounds_adapters", func(t *testing.T) {
		if _, _, _, err := evidence.CompareOperationProjectionsMulti([]evidence.AdapterOperationProjectionInput{
			{AdapterID: "go-ingest", Projection: sampleOpsProjection(100)},
		}); !errors.Is(err, evidence.ErrInvalidBundleInput) {
			t.Fatalf("expected ErrInvalidBundleInput for <2 adapters, got %v", err)
		}

		if _, _, _, err := evidence.CompareOperationProjectionsMulti([]evidence.AdapterOperationProjectionInput{
			{AdapterID: "go-ingest", Projection: sampleOpsProjection(100)},
			{AdapterID: "go-ingest", Projection: sampleOpsProjection(100)},
		}); !errors.Is(err, evidence.ErrInvalidBundleInput) {
			t.Fatalf("expected ErrInvalidBundleInput for duplicate adapter, got %v", err)
		}

		nine := make([]evidence.AdapterOperationProjectionInput, 9)
		for i := range nine {
			nine[i] = evidence.AdapterOperationProjectionInput{
				AdapterID:  "adapter-" + string(rune('a'+i)),
				Projection: sampleOpsProjection(100),
			}
		}
		if _, _, _, err := evidence.CompareOperationProjectionsMulti(nine); !errors.Is(err, evidence.ErrInvalidBundleInput) {
			t.Fatalf("expected ErrInvalidBundleInput for >8 adapters, got %v", err)
		}
	})

	t.Run("report_validates_against_schema_and_enforces_1mib_limit", func(t *testing.T) {
		inputs := []evidence.AdapterOperationProjectionInput{
			{AdapterID: "go-ingest", Projection: sampleOpsProjection(100)},
			{AdapterID: "js-xdr", Projection: sampleOpsProjection(100)},
			{AdapterID: "rust-xdr", Projection: sampleOpsProjection(100)},
		}
		status, fields, diffs, err := evidence.CompareOperationProjectionsMulti(inputs)
		if err != nil {
			t.Fatal(err)
		}
		h := strings.Repeat("aa", 32)
		report := &evidence.ComparisonReportV2{
			SchemaVersion:  evidence.ComparisonSchemaVersionV2,
			ComparisonID:   "cmp_ops1_test_01",
			CaseID:         "case_ops1_test_01",
			Classification: domain.ClassificationSyntheticFixture,
			CreatedAt:      time.Now().UTC().Format(time.RFC3339),
			Status:         status,
			ComparisonContext: &evidence.ComparisonContext{
				Operation:         adapter.OperationDecodeLedgerOperations,
				ProjectionVersion: adapter.OperationProjectionVersion,
			},
			Input: evidence.ComparisonInput{
				SHA256:     strings.Repeat("bb", 32),
				ByteLength: 1024,
				Format:     adapter.InputFormatLedgerCloseMeta,
				ObjectPath: "ledgers/100.xdr",
			},
			Runs: []evidence.ComparisonRunRef{
				{AdapterID: "go-ingest", AdapterVersion: "0.1.0", SDKVersion: "v0.9.0", RunID: "run_1", RunState: domain.RunStateCompleted, ProjectionSHA256: &h, BundleManifestSHA256: &h},
				{AdapterID: "js-xdr", AdapterVersion: "0.1.0", SDKVersion: "17.4.0", RunID: "run_2", RunState: domain.RunStateCompleted, ProjectionSHA256: &h, BundleManifestSHA256: &h},
				{AdapterID: "rust-xdr", AdapterVersion: "0.1.0", SDKVersion: "30.0.0", RunID: "run_3", RunState: domain.RunStateCompleted, ProjectionSHA256: &h, BundleManifestSHA256: &h},
			},
			FieldComparisons: fields,
			Discrepancies:    diffs,
			Limitations:      []string{"ops-1 test"},
		}
		raw, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := evidence.DecodeAndValidateComparisonReportV2(raw)
		if err != nil {
			t.Fatalf("DecodeAndValidateComparisonReportV2 failed: %v", err)
		}
		if decoded.ComparisonContext == nil ||
			decoded.ComparisonContext.Operation != adapter.OperationDecodeLedgerOperations ||
			decoded.ComparisonContext.ProjectionVersion != adapter.OperationProjectionVersion {
			t.Fatalf("unexpected comparison_context: %+v", decoded.ComparisonContext)
		}

		// Legacy v2.0.0 report without comparison_context remains valid
		legacyReport := *report
		legacyReport.ComparisonContext = nil
		legacyRaw, _ := json.MarshalIndent(&legacyReport, "", "  ")
		if _, err := evidence.DecodeAndValidateComparisonReportV2(legacyRaw); err != nil {
			t.Fatalf("legacy v2.0.0 report without comparison_context failed: %v", err)
		}

		// Mismatched operation/projection_version rejected
		badPair := *report
		badPair.ComparisonContext = &evidence.ComparisonContext{
			Operation:         adapter.OperationDecodeLedgerOperations,
			ProjectionVersion: adapter.ProjectionVersion,
		}
		badPairRaw, _ := json.MarshalIndent(&badPair, "", "  ")
		if _, err := evidence.DecodeAndValidateComparisonReportV2(badPairRaw); !errors.Is(err, evidence.ErrManifestInvalid) {
			t.Fatalf("expected ErrManifestInvalid for mismatched comparison_context, got %v", err)
		}

		// Missing required projection_version inside comparison_context rejected by schema
		missingFieldRaw := bytes.ReplaceAll(
			raw,
			[]byte(`"projection_version": "ops-1"`),
			[]byte(`"extra_field": "x"`),
		)
		if _, err := evidence.DecodeAndValidateComparisonReportV2(missingFieldRaw); !errors.Is(err, evidence.ErrManifestInvalid) {
			t.Fatalf("expected ErrManifestInvalid for invalid comparison_context schema, got %v", err)
		}

		// Unknown operation rejected
		badOp := *report
		badOp.ComparisonContext = &evidence.ComparisonContext{
			Operation:         "unknown_op",
			ProjectionVersion: "ops-1",
		}
		badOpRaw, _ := json.MarshalIndent(&badOp, "", "  ")
		if _, err := evidence.DecodeAndValidateComparisonReportV2(badOpRaw); !errors.Is(err, evidence.ErrManifestInvalid) {
			t.Fatalf("expected ErrManifestInvalid for unknown operation, got %v", err)
		}

		oversized := make([]byte, evidence.MaxManifestBytes+1)
		if _, err := evidence.DecodeAndValidateComparisonReportV2(oversized); !errors.Is(err, evidence.ErrManifestInvalid) {
			t.Fatalf("expected ErrManifestInvalid for >1MiB report, got %v", err)
		}
	})
}
