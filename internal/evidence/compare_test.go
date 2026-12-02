package evidence_test

import (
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

func sampleProjection(seq uint32, hashes []string) *adapter.LedgerSemanticProjection {
	return &adapter.LedgerSemanticProjection{
		ProjectionVersion: adapter.ProjectionVersion,
		XDRType:           adapter.InputFormatLedgerCloseMeta,
		OuterVariant:      1,
		Ledger: adapter.LedgerProjection{
			Sequence:           seq,
			ProtocolVersion:    21,
			CloseTimeUnix:      1700000100,
			LedgerHash:         strings.Repeat("1", 64),
			PreviousLedgerHash: strings.Repeat("2", 64),
		},
		Transactions: adapter.TransactionsProjection{
			Total:           uint32(len(hashes)),
			Successful:      uint32(len(hashes)),
			Failed:          0,
			Hashes:          hashes,
			HashesTruncated: false,
		},
	}
}

func TestCompareProjections_MatchAndExactPathDiscrepancies(t *testing.T) {
	hA := strings.Repeat("a", 64)
	hB := strings.Repeat("b", 64)

	pGo := sampleProjection(100, []string{hA, hB})
	pJS := sampleProjection(100, []string{hA, hB})

	status, fields, diffs := evidence.CompareProjections(pGo, pJS)
	if status != evidence.ComparisonStatusMatch || len(diffs) != 0 || len(fields) == 0 {
		t.Fatalf("expected match with 0 diffs, got status=%s diffs=%v", status, diffs)
	}

	// Array order difference must be detected at exact JSON path, never sorted away.
	pJSReordered := sampleProjection(100, []string{hB, hA})
	status, _, diffs = evidence.CompareProjections(pGo, pJSReordered)
	if status != evidence.ComparisonStatusMismatch || len(diffs) != 2 {
		t.Fatalf("expected mismatch with 2 hash diffs, got status=%s diffs=%+v", status, diffs)
	}
	if diffs[0].Path != "$.transactions.hashes[0]" || diffs[1].Path != "$.transactions.hashes[1]" {
		t.Fatalf("unexpected diff paths: %+v", diffs)
	}

	// Nested scalar mismatch.
	pJSDiffSeq := sampleProjection(101, []string{hA, hB})
	status, _, diffs = evidence.CompareProjections(pGo, pJSDiffSeq)
	if status != evidence.ComparisonStatusMismatch || len(diffs) != 1 || diffs[0].Path != "$.ledger.sequence" {
		t.Fatalf("expected $.ledger.sequence mismatch, got status=%s diffs=%+v", status, diffs)
	}
}

func TestWriteAndVerifyComparisonReport_AndTamperDetection(t *testing.T) {
	evRoot := t.TempDir()
	start := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
	end := start.Add(time.Second)

	in1 := makeCompletedBuildInput(t, "run_cmp_go_01", 100, start, end)
	wr1, err := evidence.WriteBundle(evRoot, in1)
	if err != nil {
		t.Fatalf("WriteBundle 1: %v", err)
	}

	// Second run using the same verified input.
	in2 := in1
	run2 := *in1.Run
	run2.RunID = "run_cmp_js_01"
	in2.Run = &run2
	// Keep AdapterOutput nil/failed or create a matching non-completed run? Wait: let's use a failed second run or matching run.
	// Here we test WriteBundle 2 with identical verified input as a failed run to test mixed/verified comparison linking.
	run2.State = domain.RunStateFailed
	run2.Outcome = nil
	in2.AdapterOutput = nil
	in2.Assertions = nil
	wr2, err := evidence.WriteBundle(evRoot, in2)
	if err != nil {
		t.Fatalf("WriteBundle 2: %v", err)
	}

	execDone := "completed"
	decOK := "success"
	projHash := strings.Repeat("c", 64)
	report := &evidence.ComparisonReport{
		SchemaVersion:  evidence.ComparisonSchemaVersion,
		ComparisonID:   "cmp_test_01",
		CaseID:         in1.Case.CaseID,
		Classification: in1.Case.Classification,
		CreatedAt:      end.UTC().Format(time.RFC3339),
		Status:         evidence.ComparisonStatusFailed,
		Input: evidence.ComparisonInput{
			SHA256:     in1.VerifiedInput.SHA256(),
			ByteLength: in1.VerifiedInput.ByteLength(),
			Format:     in1.Case.Input.Format,
			ObjectPath: in1.VerifiedInput.ObjectPath(),
		},
		Runs: []evidence.ComparisonRunRef{
			{
				AdapterID:            adapter.AdapterIDGoIngest,
				AdapterVersion:       adapter.DefaultGoAdapterVersion,
				SDKVersion:           adapter.PinnedGoSDKVersion,
				RunID:                wr1.Manifest.RunID,
				RunState:             wr1.Manifest.Run.State,
				RunOutcome:           wr1.Manifest.Run.Outcome,
				ExecutionStatus:      &execDone,
				DecodeStatus:         &decOK,
				ProjectionSHA256:     &projHash,
				BundleManifestSHA256: &wr1.ManifestSHA256,
			},
			{
				AdapterID:            adapter.AdapterIDJSXDR,
				AdapterVersion:       adapter.DefaultJSAdapterVersion,
				SDKVersion:           adapter.PinnedJSSDKVersion,
				RunID:                wr2.Manifest.RunID,
				RunState:             wr2.Manifest.Run.State,
				RunOutcome:           nil,
				BundleManifestSHA256: &wr2.ManifestSHA256,
			},
		},
		FieldComparisons: []evidence.FieldComparison{},
		Discrepancies:    []evidence.Discrepancy{},
		Limitations:      []string{},
	}

	wrCmp, err := evidence.WriteComparisonReport(evRoot, report)
	if err != nil {
		t.Fatalf("WriteComparisonReport: %v", err)
	}
	if _, err := os.Stat(wrCmp.MarkdownPath); err != nil {
		t.Fatalf("expected markdown comparison report: %v", err)
	}

	// Independent verification succeeds.
	if _, err := evidence.VerifyComparisonReport(evRoot, "cmp_test_01"); err != nil {
		t.Fatalf("VerifyComparisonReport: %v", err)
	}

	// Duplicate comparison ID refused.
	if _, err := evidence.WriteComparisonReport(evRoot, report); !errors.Is(err, evidence.ErrBundleExists) {
		t.Errorf("expected ErrBundleExists on duplicate WriteComparisonReport, got %v", err)
	}

	// Tampered comparison JSON is rejected.
	cmpJSONPath := filepath.Join(evRoot, "cmp_test_01.json")
	_ = os.Chmod(cmpJSONPath, 0o600)
	_ = os.WriteFile(cmpJSONPath, []byte(`{"schema_version":"1.0.0","tampered":true}`), 0o400)
	if _, err := evidence.VerifyComparisonReport(evRoot, "cmp_test_01"); err == nil {
		t.Fatal("expected VerifyComparisonReport to reject tampered JSON")
	}
}
