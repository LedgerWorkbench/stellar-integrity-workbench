package evidence_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/adapter"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/domain"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/evidence"
)

func TestCompareProjectionsMulti_ThreeWayAgreementAndDisagreements(t *testing.T) {
	hA := strings.Repeat("a", 64)
	hB := strings.Repeat("b", 64)

	t.Run("three_adapters_agree", func(t *testing.T) {
		inputs := []evidence.AdapterProjectionInput{
			{AdapterID: adapter.AdapterIDGoIngest, Projection: sampleProjection(100, []string{hA, hB})},
			{AdapterID: adapter.AdapterIDJSXDR, Projection: sampleProjection(100, []string{hA, hB})},
			{AdapterID: adapter.AdapterIDRustXDR, Projection: sampleProjection(100, []string{hA, hB})},
		}
		status, fields, diffs, err := evidence.CompareProjectionsMulti(inputs)
		if err != nil {
			t.Fatalf("CompareProjectionsMulti: %v", err)
		}
		if status != evidence.ComparisonStatusMatch || len(diffs) != 0 || len(fields) == 0 {
			t.Fatalf("expected match with 0 diffs, got status=%s diffs=%+v", status, diffs)
		}
		// Deterministic across repeated comparisons.
		status2, fields2, diffs2, err := evidence.CompareProjectionsMulti(inputs)
		if err != nil {
			t.Fatalf("CompareProjectionsMulti repeat: %v", err)
		}
		b1, _ := json.Marshal(fields)
		b2, _ := json.Marshal(fields2)
		if status != status2 || len(diffs2) != 0 || !bytes.Equal(b1, b2) {
			t.Fatalf("non-deterministic comparison output")
		}
	})

	t.Run("two_agree_one_disagrees", func(t *testing.T) {
		inputs := []evidence.AdapterProjectionInput{
			{AdapterID: adapter.AdapterIDGoIngest, Projection: sampleProjection(100, []string{hA, hB})},
			{AdapterID: adapter.AdapterIDJSXDR, Projection: sampleProjection(100, []string{hA, hB})},
			{AdapterID: adapter.AdapterIDRustXDR, Projection: sampleProjection(101, []string{hA, hB})},
		}
		status, _, diffs, err := evidence.CompareProjectionsMulti(inputs)
		if err != nil {
			t.Fatalf("CompareProjectionsMulti: %v", err)
		}
		if status != evidence.ComparisonStatusMismatch || len(diffs) != 1 {
			t.Fatalf("expected mismatch with 1 diff, got status=%s diffs=%+v", status, diffs)
		}
		if diffs[0].Path != "$.ledger.sequence" || len(diffs[0].Groups) != 2 {
			t.Fatalf("unexpected diff: %+v", diffs[0])
		}
		if len(diffs[0].Groups[0].Adapters) != 2 || len(diffs[0].Groups[1].Adapters) != 1 || diffs[0].Groups[1].Adapters[0] != adapter.AdapterIDRustXDR {
			t.Fatalf("unexpected disagreement groups: %+v", diffs[0].Groups)
		}
	})

	t.Run("all_three_disagree", func(t *testing.T) {
		inputs := []evidence.AdapterProjectionInput{
			{AdapterID: adapter.AdapterIDGoIngest, Projection: sampleProjection(100, []string{hA})},
			{AdapterID: adapter.AdapterIDJSXDR, Projection: sampleProjection(101, []string{hA})},
			{AdapterID: adapter.AdapterIDRustXDR, Projection: sampleProjection(102, []string{hA})},
		}
		status, _, diffs, err := evidence.CompareProjectionsMulti(inputs)
		if err != nil {
			t.Fatalf("CompareProjectionsMulti: %v", err)
		}
		if status != evidence.ComparisonStatusMismatch || len(diffs) != 1 || len(diffs[0].Groups) != 3 {
			t.Fatalf("expected 3 disagreement groups, got status=%s diffs=%+v", status, diffs)
		}
	})

	t.Run("inconclusive_on_nil_projection", func(t *testing.T) {
		inputs := []evidence.AdapterProjectionInput{
			{AdapterID: adapter.AdapterIDGoIngest, Projection: sampleProjection(100, []string{hA})},
			{AdapterID: adapter.AdapterIDJSXDR, Projection: nil},
			{AdapterID: adapter.AdapterIDRustXDR, Projection: sampleProjection(100, []string{hA})},
		}
		status, fields, diffs, err := evidence.CompareProjectionsMulti(inputs)
		if err != nil {
			t.Fatalf("CompareProjectionsMulti: %v", err)
		}
		if status != evidence.ComparisonStatusInconclusive || len(diffs) != 0 || len(fields) != 1 || fields[0].Status != evidence.FieldUnavailable {
			t.Fatalf("expected inconclusive, got status=%s fields=%+v diffs=%+v", status, fields, diffs)
		}
	})

	t.Run("rejects_duplicate_and_out_of_range_adapters", func(t *testing.T) {
		if _, _, _, err := evidence.CompareProjectionsMulti([]evidence.AdapterProjectionInput{
			{AdapterID: adapter.AdapterIDGoIngest, Projection: sampleProjection(100, nil)},
		}); !errors.Is(err, evidence.ErrInvalidBundleInput) {
			t.Fatalf("expected ErrInvalidBundleInput for <2 adapters, got %v", err)
		}
		if _, _, _, err := evidence.CompareProjectionsMulti([]evidence.AdapterProjectionInput{
			{AdapterID: adapter.AdapterIDGoIngest, Projection: sampleProjection(100, nil)},
			{AdapterID: adapter.AdapterIDGoIngest, Projection: sampleProjection(100, nil)},
		}); !errors.Is(err, evidence.ErrInvalidBundleInput) {
			t.Fatalf("expected ErrInvalidBundleInput for duplicate adapter, got %v", err)
		}
	})
}

func TestWriteAndVerifyComparisonReportV2_AndValidationChecks(t *testing.T) {
	evRoot := t.TempDir()
	start := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	end := start.Add(time.Second)

	makeRun := func(runID, adapterID, adapterVer, sdkVer string, completed bool) *evidence.WriteResult {
		in := makeCompletedBuildInput(t, runID, 100, start, end)
		runCopy := *in.Run
		runCopy.AdapterID = adapterID
		in.AdapterTarget = adapter.RequestTarget{
			AdapterID:      adapterID,
			AdapterVersion: adapterVer,
			SDKVersion:     sdkVer,
		}
		if !completed {
			runCopy.State = domain.RunStateFailed
			runCopy.Outcome = nil
			in.AdapterOutput = nil
			in.Assertions = nil
		}
		in.Run = &runCopy
		wr, err := evidence.WriteBundle(evRoot, in)
		if err != nil {
			t.Fatalf("WriteBundle(%s): %v", runID, err)
		}
		return wr
	}

	wrGo := makeRun("run_v2_go_01", adapter.AdapterIDGoIngest, adapter.DefaultGoAdapterVersion, adapter.PinnedGoSDKVersion, true)
	wrJS := makeRun("run_v2_js_01", adapter.AdapterIDJSXDR, adapter.DefaultJSAdapterVersion, adapter.PinnedJSSDKVersion, false)
	wrRust := makeRun("run_v2_rust_01", adapter.AdapterIDRustXDR, adapter.DefaultRustAdapterVersion, adapter.PinnedRustSDKVersion, false)

	pGo := sampleProjection(100, []string{})
	pJS := sampleProjection(100, []string{})
	pRust := sampleProjection(100, []string{})
	status, fields, diffs, err := evidence.CompareProjectionsMulti([]evidence.AdapterProjectionInput{
		{AdapterID: adapter.AdapterIDGoIngest, Projection: pGo},
		{AdapterID: adapter.AdapterIDJSXDR, Projection: pJS},
		{AdapterID: adapter.AdapterIDRustXDR, Projection: pRust},
	})
	if err != nil {
		t.Fatalf("CompareProjectionsMulti: %v", err)
	}

	execDone := "completed"
	decOK := "success"
	projHash := strings.Repeat("c", 64)
	buildRef := func(wr *evidence.WriteResult, id, ver, sdk string) evidence.ComparisonRunRef {
		return evidence.ComparisonRunRef{
			AdapterID:            id,
			AdapterVersion:       ver,
			SDKVersion:           sdk,
			RunID:                wr.Manifest.RunID,
			RunState:             wr.Manifest.Run.State,
			RunOutcome:           wr.Manifest.Run.Outcome,
			ExecutionStatus:      &execDone,
			DecodeStatus:         &decOK,
			ProjectionSHA256:     &projHash,
			BundleManifestSHA256: &wr.ManifestSHA256,
		}
	}

	report := &evidence.ComparisonReportV2{
		SchemaVersion:  evidence.ComparisonSchemaVersionV2,
		ComparisonID:   "cmp_v2_test_01",
		CaseID:         wrGo.Manifest.CaseID,
		Classification: wrGo.Manifest.Classification,
		CreatedAt:      end.UTC().Format(time.RFC3339),
		Status:         status,
		ComparisonContext: &evidence.ComparisonContext{
			Operation:         adapter.OperationDecodeLedgerMeta,
			ProjectionVersion: adapter.ProjectionVersion,
		},
		Input: evidence.ComparisonInput{
			SHA256:     wrGo.Manifest.Input.SHA256,
			ByteLength: wrGo.Manifest.Input.ByteLength,
			Format:     wrGo.Manifest.Input.Format,
			ObjectPath: wrGo.Manifest.Input.ObjectPath,
		},
		Runs: []evidence.ComparisonRunRef{
			buildRef(wrGo, adapter.AdapterIDGoIngest, adapter.DefaultGoAdapterVersion, adapter.PinnedGoSDKVersion),
			buildRef(wrJS, adapter.AdapterIDJSXDR, adapter.DefaultJSAdapterVersion, adapter.PinnedJSSDKVersion),
			buildRef(wrRust, adapter.AdapterIDRustXDR, adapter.DefaultRustAdapterVersion, adapter.PinnedRustSDKVersion),
		},
		FieldComparisons: fields,
		Discrepancies:    diffs,
		Limitations:      []string{},
	}

	wrCmp, err := evidence.WriteComparisonReportV2(evRoot, report)
	if err != nil {
		t.Fatalf("WriteComparisonReportV2: %v", err)
	}
	if _, err := os.Stat(wrCmp.MarkdownPath); err != nil {
		t.Fatalf("expected markdown v2 report: %v", err)
	}

	vr, err := evidence.VerifyComparisonReport(evRoot, "cmp_v2_test_01")
	if err != nil {
		t.Fatalf("VerifyComparisonReport(v2): %v", err)
	}
	if len(vr.VerifiedRuns) != 3 {
		t.Fatalf("expected 3 verified runs, got %d", len(vr.VerifiedRuns))
	}

	t.Run("rejects_duplicate_run_ids_and_missing_bundle", func(t *testing.T) {
		bad := *report
		bad.ComparisonID = "cmp_v2_dup_run"
		bad.Runs = append([]evidence.ComparisonRunRef{}, report.Runs...)
		bad.Runs[2].RunID = bad.Runs[0].RunID
		if _, err := evidence.WriteComparisonReportV2(evRoot, &bad); !errors.Is(err, evidence.ErrManifestInvalid) {
			t.Fatalf("expected ErrManifestInvalid for duplicate run_id, got %v", err)
		}

		missing := *report
		missing.ComparisonID = "cmp_v2_missing_bundle"
		missing.Runs = append([]evidence.ComparisonRunRef{}, report.Runs...)
		missing.Runs[2].RunID = "run_does_not_exist"
		if _, err := evidence.WriteComparisonReportV2(evRoot, &missing); err == nil {
			t.Fatal("expected error for missing referenced run bundle")
		}
	})

	t.Run("rejects_input_digest_mismatch", func(t *testing.T) {
		mismatch := *report
		mismatch.ComparisonID = "cmp_v2_bad_digest"
		mismatch.Input.SHA256 = strings.Repeat("f", 64)
		if _, err := evidence.WriteComparisonReportV2(evRoot, &mismatch); !errors.Is(err, evidence.ErrInvalidBundleInput) {
			t.Fatalf("expected ErrInvalidBundleInput for input digest mismatch, got %v", err)
		}
		_ = filepath.Join(evRoot, "cmp_v2_bad_digest.json")
	})

	t.Run("rejects_missing_and_invalid_comparison_context", func(t *testing.T) {
		noCtx := *report
		noCtx.ComparisonID = "cmp_v2_no_ctx"
		noCtx.ComparisonContext = nil
		if _, err := evidence.WriteComparisonReportV2(evRoot, &noCtx); !errors.Is(err, evidence.ErrInvalidBundleInput) {
			t.Fatalf("expected ErrInvalidBundleInput for nil comparison_context, got %v", err)
		}

		badPair := *report
		badPair.ComparisonID = "cmp_v2_bad_ctx_pair"
		badPair.ComparisonContext = &evidence.ComparisonContext{
			Operation:         adapter.OperationDecodeLedgerMeta,
			ProjectionVersion: adapter.OperationProjectionVersion,
		}
		if _, err := evidence.WriteComparisonReportV2(evRoot, &badPair); !errors.Is(err, evidence.ErrInvalidBundleInput) {
			t.Fatalf("expected ErrInvalidBundleInput for mismatched comparison_context, got %v", err)
		}

		badOp := *report
		badOp.ComparisonID = "cmp_v2_bad_ctx_op"
		badOp.ComparisonContext = &evidence.ComparisonContext{
			Operation:         "unknown_op",
			ProjectionVersion: adapter.ProjectionVersion,
		}
		if _, err := evidence.WriteComparisonReportV2(evRoot, &badOp); !errors.Is(err, evidence.ErrInvalidBundleInput) {
			t.Fatalf("expected ErrInvalidBundleInput for unknown comparison_context.operation, got %v", err)
		}
	})
}
