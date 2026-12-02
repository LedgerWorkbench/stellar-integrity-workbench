package evidence_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/adapter"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/domain"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/evidence"
)

func buildOpProjection(txCount, opsPerTx int, opCode string, txResCode string, innerCode *string) *adapter.OperationSemanticProjection {
	opCounts := map[string]uint32{}
	if txCount > 0 && opsPerTx > 0 {
		opCounts["BEGIN_SPONSORING_FUTURE_RESERVES"] = uint32(txCount * opsPerTx)
	}
	txs := make([]adapter.OperationTxProcessingEntry, txCount)
	for i := 0; i < txCount; i++ {
		codes := make([]string, opsPerTx)
		for j := 0; j < opsPerTx; j++ {
			codes[j] = opCode
		}
		h := fmt.Sprintf("%064x", i+1)
		txs[i] = adapter.OperationTxProcessingEntry{
			TxHash:            h,
			TxResultCode:      txResCode,
			HasInnerResult:    innerCode != nil,
			InnerTxResultCode: innerCode,
			TxMetaVersion:     4,
			OpMetaCount:       uint32(opsPerTx),
			OpResultCodes:     codes,
		}
	}
	return &adapter.OperationSemanticProjection{
		ProjectionVersion: adapter.OperationProjectionVersion,
		XDRType:           adapter.InputFormatLedgerCloseMeta,
		OuterVariant:      2,
		Ledger: adapter.LedgerProjection{
			Sequence:           65695102,
			ProtocolVersion:    30,
			CloseTimeUnix:      1795761582,
			LedgerHash:         strings.Repeat("a", 64),
			PreviousLedgerHash: strings.Repeat("b", 64),
		},
		TxSetSummary: adapter.TxSetSummaryProjection{
			EnvelopeCount: uint32(txCount),
			EnvelopeTypeCounts: adapter.EnvelopeTypeCounts{
				TxV0:    0,
				Tx:      uint32(txCount),
				FeeBump: 0,
			},
			OpTypeCounts:     opCounts,
			MuxedSourceCount: 0,
		},
		TxProcessing: txs,
	}
}

func buildOpComparisonReportV2(projs []*adapter.OperationSemanticProjection, adapterIDs []string, mismatch bool) ([]byte, int, int, error) {
	var fields []evidence.MultiFieldComparison
	var diffs []evidence.MultiDiscrepancy

	addField := func(path string, vals map[string]any) {
		status := evidence.FieldMatch
		if mismatch {
			status = evidence.FieldMismatch
			groups := make([]evidence.DisagreementGroup, 0, len(adapterIDs))
			for _, id := range adapterIDs {
				groups = append(groups, evidence.DisagreementGroup{
					Value:    vals[id],
					Adapters: []string{id},
				})
			}
			diffs = append(diffs, evidence.MultiDiscrepancy{
				Path:   path,
				Values: vals,
				Groups: groups,
				Detail: fmt.Sprintf("adapters disagreed on %s", path),
			})
		}
		fields = append(fields, evidence.MultiFieldComparison{
			Path:   path,
			Status: status,
			Values: vals,
		})
	}

	// Compare ledger & tx_set_summary fields
	seqVals := map[string]any{}
	for idx, id := range adapterIDs {
		seqVals[id] = projs[idx].Ledger.Sequence
	}
	addField("$.ledger.sequence", seqVals)

	// Compare all tx_processing[i] leaf fields (6 per tx + k op_result_codes)
	for i := range projs[0].TxProcessing {
		hashVals := map[string]any{}
		resVals := map[string]any{}
		hasInnerVals := map[string]any{}
		innerVals := map[string]any{}
		metaVVals := map[string]any{}
		opMetaVals := map[string]any{}
		for idx, id := range adapterIDs {
			hashVals[id] = projs[idx].TxProcessing[i].TxHash
			resVals[id] = projs[idx].TxProcessing[i].TxResultCode
			hasInnerVals[id] = projs[idx].TxProcessing[i].HasInnerResult
			innerVals[id] = projs[idx].TxProcessing[i].InnerTxResultCode
			metaVVals[id] = projs[idx].TxProcessing[i].TxMetaVersion
			opMetaVals[id] = projs[idx].TxProcessing[i].OpMetaCount
		}
		addField(fmt.Sprintf("$.tx_processing[%d].tx_hash", i), hashVals)
		addField(fmt.Sprintf("$.tx_processing[%d].tx_result_code", i), resVals)
		addField(fmt.Sprintf("$.tx_processing[%d].has_inner_result", i), hasInnerVals)
		addField(fmt.Sprintf("$.tx_processing[%d].inner_tx_result_code", i), innerVals)
		addField(fmt.Sprintf("$.tx_processing[%d].tx_meta_version", i), metaVVals)
		addField(fmt.Sprintf("$.tx_processing[%d].op_meta_count", i), opMetaVals)

		for j := range projs[0].TxProcessing[i].OpResultCodes {
			opVals := map[string]any{}
			for idx, id := range adapterIDs {
				opVals[id] = projs[idx].TxProcessing[i].OpResultCodes[j]
			}
			addField(fmt.Sprintf("$.tx_processing[%d].op_result_codes[%d]", i, j), opVals)
		}
	}

	runs := make([]evidence.ComparisonRunRef, len(adapterIDs))
	outcomePass := domain.RunOutcomePass
	execCompleted := adapter.ExecutionStatusCompleted
	decodeOK := adapter.DecodeStatusSuccess
	projHash := strings.Repeat("c", 64)
	manHash := strings.Repeat("e", 64)
	for i, id := range adapterIDs {
		runs[i] = evidence.ComparisonRunRef{
			AdapterID:            id,
			AdapterVersion:       "0.1.0",
			SDKVersion:           "1.0.0",
			RunID:                fmt.Sprintf("run_%s", id),
			RunState:             domain.RunStateCompleted,
			RunOutcome:           &outcomePass,
			ExecutionStatus:      &execCompleted,
			DecodeStatus:         &decodeOK,
			ProjectionSHA256:     &projHash,
			BundleManifestSHA256: &manHash,
		}
	}

	status := evidence.ComparisonStatusMatch
	if mismatch {
		status = evidence.ComparisonStatusMismatch
	}
	report := evidence.ComparisonReportV2{
		SchemaVersion:  evidence.ComparisonSchemaVersionV2,
		ComparisonID:   "cmp_budget_test",
		CaseID:         "budget_case",
		Classification: domain.ClassificationHistoricalRegression,
		CreatedAt:      "2026-12-03T00:00:00Z",
		Status:         status,
		Input: evidence.ComparisonInput{
			Format: "LedgerCloseMeta",
			SHA256: strings.Repeat("d", 64),
		},
		Runs:             runs,
		FieldComparisons: fields,
		Discrepancies:    diffs,
		Limitations:      []string{"bounded ops-1 budget verification"},
	}

	raw, err := json.MarshalIndent(report, "", "  ")
	return raw, len(fields), len(diffs), err
}

func TestOperationBudgetMeasurements(t *testing.T) {
	inner := "txSUCCESS"
	longOp := "opINNER:BEGIN_SPONSORING_FUTURE_RESERVES_RESULT:-1"
	shortOp := "opINNER:PAYMENT_RESULT:0"

	scenarios := []struct {
		name      string
		txs       int
		opsPerTx  int
		opCode    string
		txRes     string
		innerCode *string
	}{
		{"1_small_1tx_1op", 1, 1, shortOp, "txSUCCESS", nil},
		{"2_typical_10tx_2op", 10, 2, shortOp, "txSUCCESS", nil},
		{"3_large_100tx_10op", 100, 10, shortOp, "txSUCCESS", nil},
		{"4_max_txs_256tx_1op", 256, 1, shortOp, "txSUCCESS", nil},
		{"5_many_ops_10tx_100op", 10, 100, shortOp, "txSUCCESS", nil},
		{"6_large_op_results_256tx_10op", 256, 10, shortOp, "txFEE_BUMP_INNER_SUCCESS", &inner},
		{"7_max_enum_256tx_10op_long", 256, 10, longOp, "txFEE_BUMP_INNER_FAILED", &inner},
	}

	for _, sc := range scenarios {
		p := buildOpProjection(sc.txs, sc.opsPerTx, sc.opCode, sc.txRes, sc.innerCode)
		raw, err := json.Marshal(p)
		if err != nil {
			t.Fatalf("%s: marshal error: %v", sc.name, err)
		}
		validErr := adapter.ValidateOperationSemanticProjection(p)
		t.Logf("PROJECTION %-32s txs=%3d ops=%4d bytes=%6d (<=24KiB? %v, valid=%v)",
			sc.name, sc.txs, sc.txs*sc.opsPerTx, len(raw), len(raw) <= adapter.MaxOperationProjectionBytes, validErr == nil)
	}

	// Now measure ComparisonReportV2 sizes at 128 KiB boundary and at 256tx_10op (and smaller)
	adapter3 := []string{"go-ingest", "js-xdr", "rust-xdr"}
	adapter8 := []string{"a1", "a2", "a3", "a4", "a5", "a6", "a7", "a8"}

	for _, cfg := range []struct {
		name     string
		txs      int
		opsPerTx int
		opCode   string
		adapters []string
		mismatch bool
	}{
		{"8_3way_match_256tx_10op", 256, 10, shortOp, adapter3, false},
		{"9_8way_match_256tx_10op", 256, 10, shortOp, adapter8, false},
		{"10_8way_mismatch_256tx_10op", 256, 10, shortOp, adapter8, true},
		{"11_8way_mismatch_128tx_4op", 128, 4, longOp, adapter8, true},
		{"12_8way_mismatch_64tx_4op", 64, 4, longOp, adapter8, true},
		{"13_8way_mismatch_32tx_4op", 32, 4, longOp, adapter8, true},
		{"14_8way_mismatch_32tx_8op_256", 32, 8, longOp, adapter8, true},
	} {
		projs := make([]*adapter.OperationSemanticProjection, len(cfg.adapters))
		for idx := range cfg.adapters {
			code := cfg.opCode
			if cfg.mismatch {
				code = fmt.Sprintf("opINNER:PAYMENT_RESULT:%d", -(idx + 1))
			}
			p := buildOpProjection(cfg.txs, cfg.opsPerTx, code, "txSUCCESS", nil)
			if cfg.mismatch {
				p.Ledger.Sequence = uint32(65695100 + idx)
				for i := range p.TxProcessing {
					p.TxProcessing[i].TxHash = fmt.Sprintf("%064x", idx*1000+i+1)
				}
			}
			projs[idx] = p
		}
		projRaw, _ := json.Marshal(projs[0])
		repRaw, fc, dc, err := buildOpComparisonReportV2(projs, cfg.adapters, cfg.mismatch)
		if err != nil {
			t.Fatalf("%s: report error: %v", cfg.name, err)
		}
		t.Logf("REPORT     %-32s projB=%6d adapters=%d fields=%4d diffs=%4d reportB=%7d (<=1MiB? %v)",
			cfg.name, len(projRaw), len(cfg.adapters), fc, dc, len(repRaw), int64(len(repRaw)) <= evidence.MaxManifestBytes)
		if cfg.txs <= adapter.MaxProjectedOperationTxs && cfg.txs*cfg.opsPerTx <= adapter.MaxProjectedOperationsTotal {
			if int64(len(repRaw)) > evidence.MaxManifestBytes {
				t.Fatalf("%s exceeded MaxManifestBytes: %d > %d", cfg.name, len(repRaw), evidence.MaxManifestBytes)
			}
		}
	}
}
