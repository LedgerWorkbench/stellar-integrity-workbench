package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/adapter"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/evidence"
)

func TestWorker_CompareOps1_ThreeWayParityAcrossV0V1V2(t *testing.T) {
	cases := []struct {
		name string
		xdr  []byte
		seq  uint32
	}{
		{
			name: "V0_single_tx",
			xdr:  makeSyntheticLedgerV0XDR(t, 200, 21),
			seq:  200,
		},
		{
			name: "V1_fee_bump_and_failed_tx",
			xdr:  makeSyntheticLedgerV1WithCountsXDR(t, 201, 22, 3, true),
			seq:  201,
		},
		{
			name: "V2_parallel_tx_phases",
			xdr:  makeSyntheticLedgerV2ParallelXDR(t, 202, 23),
			seq:  202,
		},
		{
			name: "V1_empty_tx_set",
			xdr:  makeSyntheticLedgerV1WithCountsXDR(t, 203, 22, 0, false),
			seq:  203,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			manifestPath, inputRoot, relObjPath, outDir, _ := makeSyntheticCorpusAndManifest(t, tc.xdr, tc.seq)
			cfg := runConfig{
				ManifestPath:      manifestPath,
				InputRoot:         inputRoot,
				InputObject:       relObjPath,
				OutputDir:         outDir,
				Operation:         adapter.OperationDecodeLedgerOperations,
				JSONOutput:        true,
				TimeoutMs:         adapter.DefaultTimeoutMs,
				MaxInputBytes:     adapter.MaxInputBytes,
				MaxOutputBytes:    adapter.MaxOutputBytes,
				adapterBinaryPath: testGoIngestBin,
			}

			cmpBytes, exitCode, err := executeCompare(context.Background(), cfg, discardLogger())
			if err != nil {
				t.Fatalf("executeCompare(ops-1) failed: %v", err)
			}
			if exitCode != exitOK {
				t.Fatalf("exitCode = %d, want %d", exitCode, exitOK)
			}

			report, err := evidence.DecodeAndValidateComparisonReportV2(cmpBytes)
			if err != nil {
				t.Fatalf("DecodeAndValidateComparisonReportV2: %v", err)
			}
			if report.Status != evidence.ComparisonStatusMatch {
				t.Fatalf("status = %q, want %q (diffs=%+v)", report.Status, evidence.ComparisonStatusMatch, report.Discrepancies)
			}
			if len(report.Discrepancies) != 0 {
				t.Fatalf("discrepancies = %d, want 0", len(report.Discrepancies))
			}
			if len(report.Runs) != 3 {
				t.Fatalf("runs = %d, want 3", len(report.Runs))
			}
			if report.ComparisonContext == nil ||
				report.ComparisonContext.Operation != adapter.OperationDecodeLedgerOperations ||
				report.ComparisonContext.ProjectionVersion != adapter.OperationProjectionVersion {
				t.Fatalf("unexpected comparison_context: %+v", report.ComparisonContext)
			}

			var firstProjSHA string
			for i, r := range report.Runs {
				if r.ProjectionSHA256 == nil || *r.ProjectionSHA256 == "" {
					t.Fatalf("run[%d] (%s) missing ProjectionSHA256", i, r.AdapterID)
				}
				if r.BundleManifestSHA256 == nil || *r.BundleManifestSHA256 == "" {
					t.Fatalf("run[%d] (%s) missing BundleManifestSHA256", i, r.AdapterID)
				}
				if i == 0 {
					firstProjSHA = *r.ProjectionSHA256
				} else if *r.ProjectionSHA256 != firstProjSHA {
					t.Fatalf("adapter %s ProjectionSHA256 = %q, want %q", r.AdapterID, *r.ProjectionSHA256, firstProjSHA)
				}
			}

			var sawOpsVersion bool
			for _, fc := range report.FieldComparisons {
				if fc.Path == "$.projection_version" {
					sawOpsVersion = true
					for _, id := range []string{adapter.AdapterIDGoIngest, adapter.AdapterIDJSXDR, adapter.AdapterIDRustXDR} {
						if fc.Values[id] != adapter.OperationProjectionVersion {
							t.Fatalf("projection_version for %s = %v, want %q", id, fc.Values[id], adapter.OperationProjectionVersion)
						}
					}
				}
			}
			if !sawOpsVersion {
				t.Fatalf("missing $.projection_version in field_comparisons")
			}

			if _, err := os.Stat(filepath.Join(outDir, report.ComparisonID+".json")); err != nil {
				t.Fatalf("comparison JSON missing: %v", err)
			}
			mdPath := filepath.Join(outDir, report.ComparisonID+".md")
			mdBytes, err := os.ReadFile(mdPath)
			if err != nil {
				t.Fatalf("comparison Markdown missing: %v", err)
			}
			if !strings.Contains(string(mdBytes), "decode_ledger_operations") || !strings.Contains(string(mdBytes), "ops-1") {
				t.Fatalf("comparison Markdown missing operation/projection_version context:\n%s", string(mdBytes))
			}
		})
	}
}

func TestWorker_RunOps1_GoIngest(t *testing.T) {
	xdrBytes := makeSyntheticLedgerV1WithCountsXDR(t, 210, 22, 2, true)
	manifestPath, inputRoot, relObjPath, outDir, _ := makeSyntheticCorpusAndManifest(t, xdrBytes, 210)
	cfg := runConfig{
		ManifestPath:      manifestPath,
		InputRoot:         inputRoot,
		InputObject:       relObjPath,
		OutputDir:         outDir,
		AdapterID:         adapter.AdapterIDGoIngest,
		Operation:         adapter.OperationDecodeLedgerOperations,
		JSONOutput:        true,
		TimeoutMs:         adapter.DefaultTimeoutMs,
		MaxInputBytes:     adapter.MaxInputBytes,
		MaxOutputBytes:    adapter.MaxOutputBytes,
		adapterBinaryPath: testGoIngestBin,
	}

	_, exitCode, err := executeRun(context.Background(), cfg, discardLogger())
	if err != nil {
		t.Fatalf("executeRun(ops-1) failed: %v", err)
	}
	if exitCode != exitOK {
		t.Fatalf("exitCode = %d, want %d", exitCode, exitOK)
	}
}

func TestWorker_CompareOps1_PartialFailureNotFalseMatch(t *testing.T) {
	xdrBytes := makeSyntheticLedgerV0XDR(t, 211, 21)
	manifestPath, inputRoot, relObjPath, outDir, _ := makeSyntheticCorpusAndManifest(t, xdrBytes, 211)

	badJS := filepath.Join(t.TempDir(), "fail.js")
	if err := os.WriteFile(badJS, []byte("process.exit(3);\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg := runConfig{
		ManifestPath:        manifestPath,
		InputRoot:           inputRoot,
		InputObject:         relObjPath,
		OutputDir:           outDir,
		CompareAdapters:     "go-ingest,js-xdr",
		Operation:           adapter.OperationDecodeLedgerOperations,
		JSONOutput:          true,
		TimeoutMs:           adapter.DefaultTimeoutMs,
		MaxInputBytes:       adapter.MaxInputBytes,
		MaxOutputBytes:      adapter.MaxOutputBytes,
		adapterBinaryPath:   testGoIngestBin,
		jsAdapterScriptPath: badJS,
	}

	cmpBytes, exitCode, err := executeCompare(context.Background(), cfg, discardLogger())
	if err != nil {
		t.Fatalf("executeCompare failed: %v", err)
	}
	if exitCode != exitAdapterError {
		t.Fatalf("exitCode = %d, want %d", exitCode, exitAdapterError)
	}

	report, err := evidence.DecodeAndValidateComparisonReportV2(cmpBytes)
	if err != nil {
		t.Fatalf("DecodeAndValidateComparisonReportV2: %v", err)
	}
	if report.Status != evidence.ComparisonStatusFailed {
		t.Fatalf("status = %q, want %q", report.Status, evidence.ComparisonStatusFailed)
	}
	if report.ComparisonContext == nil ||
		report.ComparisonContext.Operation != adapter.OperationDecodeLedgerOperations ||
		report.ComparisonContext.ProjectionVersion != adapter.OperationProjectionVersion {
		t.Fatalf("partial-failure report missing trusted comparison_context: %+v", report.ComparisonContext)
	}
	if len(report.FieldComparisons) != 1 || report.FieldComparisons[0].Status != evidence.FieldUnavailable {
		t.Fatalf("expected unavailable field comparison, got %+v", report.FieldComparisons)
	}
}

func TestWorker_InvalidOperationRejected(t *testing.T) {
	cfg := runConfig{
		ManifestPath:   "/tmp/m.json",
		InputRoot:      "/tmp/root",
		InputObject:    "ledgers/1.xdr",
		OutputDir:      "/tmp/out",
		Operation:      "unknown_operation",
		TimeoutMs:      1000,
		MaxInputBytes:  1024,
		MaxOutputBytes: 1024,
	}
	_, exitCode, err := executeCompare(context.Background(), cfg, discardLogger())
	if exitCode != exitUsageError {
		t.Fatalf("exitCode = %d, want %d", exitCode, exitUsageError)
	}
	var we *workerError
	if !errors.As(err, &we) || we.Code != "invalid_operation" || !strings.Contains(we.Message, "unknown_operation") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestWorker_CompareV1_PopulatesComparisonContext(t *testing.T) {
	xdrBytes := makeSyntheticLedgerV0XDR(t, 212, 21)
	manifestPath, inputRoot, relObjPath, outDir, _ := makeSyntheticCorpusAndManifest(t, xdrBytes, 212)
	cfg := runConfig{
		ManifestPath:      manifestPath,
		InputRoot:         inputRoot,
		InputObject:       relObjPath,
		OutputDir:         outDir,
		CompareAdapters:   "go-ingest,js-xdr",
		JSONOutput:        true,
		TimeoutMs:         adapter.DefaultTimeoutMs,
		MaxInputBytes:     adapter.MaxInputBytes,
		MaxOutputBytes:    adapter.MaxOutputBytes,
		adapterBinaryPath: testGoIngestBin,
	}
	cmpBytes, exitCode, err := executeCompare(context.Background(), cfg, discardLogger())
	if err != nil {
		t.Fatalf("executeCompare(v1) failed: %v", err)
	}
	if exitCode != exitOK {
		t.Fatalf("exitCode = %d, want %d\nreport: %s", exitCode, exitOK, string(cmpBytes))
	}
	report, err := evidence.DecodeAndValidateComparisonReportV2(cmpBytes)
	if err != nil {
		t.Fatalf("DecodeAndValidateComparisonReportV2: %v", err)
	}
	if report.ComparisonContext == nil ||
		report.ComparisonContext.Operation != adapter.OperationDecodeLedgerMeta ||
		report.ComparisonContext.ProjectionVersion != adapter.ProjectionVersion {
		t.Fatalf("unexpected v1 comparison_context: %+v", report.ComparisonContext)
	}
}

func TestWorker_CompareOps1_HistoricalFixtureFromEnv(t *testing.T) {
	fixturePath := os.Getenv("WORKBENCH_HISTORICAL_LCM_PATH")
	if fixturePath == "" {
		t.Skip("WORKBENCH_HISTORICAL_LCM_PATH not set; skipping network-free historical fixture parity check")
	}
	raw, err := os.ReadFile(fixturePath)
	if err != nil {
		t.Fatalf("read %s: %v", fixturePath, err)
	}
	manifestPath, inputRoot, relObjPath, outDir, _ := makeSyntheticCorpusAndManifest(t, raw, 0)
	cfg := runConfig{
		ManifestPath:      manifestPath,
		InputRoot:         inputRoot,
		InputObject:       relObjPath,
		OutputDir:         outDir,
		Operation:         adapter.OperationDecodeLedgerOperations,
		JSONOutput:        true,
		TimeoutMs:         60000,
		MaxInputBytes:     adapter.MaxInputBytes,
		MaxOutputBytes:    adapter.MaxOutputBytes,
		adapterBinaryPath: testGoIngestBin,
	}
	cmpBytes, exitCode, err := executeCompare(context.Background(), cfg, discardLogger())
	if err != nil {
		t.Fatalf("executeCompare(ops-1, %s) failed: %v", fixturePath, err)
	}
	if exitCode != exitOK {
		t.Fatalf("exitCode = %d, want %d\nreport: %s", exitCode, exitOK, string(cmpBytes))
	}
	report, err := evidence.DecodeAndValidateComparisonReportV2(cmpBytes)
	if err != nil {
		t.Fatalf("DecodeAndValidateComparisonReportV2: %v", err)
	}
	if report.Status != evidence.ComparisonStatusMatch || len(report.Discrepancies) != 0 || len(report.Runs) != 3 {
		t.Fatalf("historical ops-1 parity failed: status=%q diffs=%d runs=%d", report.Status, len(report.Discrepancies), len(report.Runs))
	}
	if report.ComparisonContext == nil ||
		report.ComparisonContext.Operation != adapter.OperationDecodeLedgerOperations ||
		report.ComparisonContext.ProjectionVersion != adapter.OperationProjectionVersion {
		t.Fatalf("unexpected comparison_context: %+v", report.ComparisonContext)
	}
	for i, r := range report.Runs {
		if r.ProjectionSHA256 == nil || *r.ProjectionSHA256 == "" {
			t.Fatalf("run[%d] (%s) has nil or empty ProjectionSHA256", i, r.AdapterID)
		}
		if r.BundleManifestSHA256 == nil || *r.BundleManifestSHA256 == "" {
			t.Fatalf("run[%d] (%s) has nil or empty BundleManifestSHA256", i, r.AdapterID)
		}
		if i > 0 && *r.ProjectionSHA256 != *report.Runs[0].ProjectionSHA256 {
			t.Fatalf("run[%d] (%s) ProjectionSHA256 = %q, want %q", i, r.AdapterID, *r.ProjectionSHA256, *report.Runs[0].ProjectionSHA256)
		}
	}
	t.Logf("historical 3-way ops-1 match: comparison_id=%s runs=%d field_comparisons=%d projection_sha256=%s",
		report.ComparisonID, len(report.Runs), len(report.FieldComparisons), *report.Runs[0].ProjectionSHA256)
}
