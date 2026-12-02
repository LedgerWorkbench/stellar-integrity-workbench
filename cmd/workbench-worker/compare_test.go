package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stellar/go-stellar-sdk/xdr"

	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/adapter"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/domain"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/evidence"
)

func makeSyntheticLedgerV0XDR(t *testing.T, seq uint32, protocol uint32) []byte {
	t.Helper()
	var h, prev, txHash xdr.Hash
	h[0] = 0x10
	prev[0] = 0x09
	txHash[0] = 0x20
	var src xdr.MuxedAccount
	src.Type = xdr.CryptoKeyTypeKeyTypeEd25519
	var pk xdr.Uint256
	pk[0] = 0x31
	src.Ed25519 = &pk

	lcm := xdr.LedgerCloseMeta{
		V: 0,
		V0: &xdr.LedgerCloseMetaV0{
			LedgerHeader: xdr.LedgerHeaderHistoryEntry{
				Hash: h,
				Header: xdr.LedgerHeader{
					LedgerVersion:      xdr.Uint32(protocol),
					PreviousLedgerHash: prev,
					LedgerSeq:          xdr.Uint32(seq),
					ScpValue: xdr.StellarValue{
						CloseTime: xdr.TimePoint(1700000100),
					},
				},
			},
			TxSet: xdr.TransactionSet{
				PreviousLedgerHash: prev,
				Txs: []xdr.TransactionEnvelope{
					{
						Type: xdr.EnvelopeTypeEnvelopeTypeTx,
						V1: &xdr.TransactionV1Envelope{
							Tx: xdr.Transaction{SourceAccount: src, Fee: 100, SeqNum: 1},
						},
					},
				},
			},
			TxProcessing: []xdr.TransactionResultMeta{
				{
					Result: xdr.TransactionResultPair{
						TransactionHash: txHash,
						Result: xdr.TransactionResult{
							Result: xdr.TransactionResultResult{
								Code:    xdr.TransactionResultCodeTxSuccess,
								Results: &[]xdr.OperationResult{},
							},
						},
					},
					TxApplyProcessing: xdr.TransactionMeta{
						V:          0,
						Operations: &[]xdr.OperationMeta{},
					},
				},
			},
		},
	}
	b, err := lcm.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal v0 lcm: %v", err)
	}
	return b
}

func makeSyntheticLedgerV1WithCountsXDR(t *testing.T, seq, protocol uint32, txCount int, includeFeeBumpAndFailed bool) []byte {
	t.Helper()
	var h, prev xdr.Hash
	h[0] = 0x11
	prev[0] = 0x08
	var src xdr.MuxedAccount
	src.Type = xdr.CryptoKeyTypeKeyTypeEd25519
	var pk xdr.Uint256
	pk[0] = 0x33
	src.Ed25519 = &pk

	txs := make([]xdr.TransactionEnvelope, 0, txCount)
	metas := make([]xdr.TransactionResultMeta, 0, txCount)
	for i := 0; i < txCount; i++ {
		var txHash xdr.Hash
		txHash[0] = byte(i >> 8)
		txHash[1] = byte(i)
		txHash[31] = 0xaa

		txs = append(txs, xdr.TransactionEnvelope{
			Type: xdr.EnvelopeTypeEnvelopeTypeTx,
			V1: &xdr.TransactionV1Envelope{
				Tx: xdr.Transaction{SourceAccount: src, Fee: 100, SeqNum: xdr.SequenceNumber(i + 1)},
			},
		})

		code := xdr.TransactionResultCodeTxSuccess
		if includeFeeBumpAndFailed && i == 1 {
			code = xdr.TransactionResultCodeTxFeeBumpInnerSuccess
		} else if includeFeeBumpAndFailed && i == 2 {
			code = xdr.TransactionResultCodeTxFailed
		}

		var res xdr.TransactionResult
		if code == xdr.TransactionResultCodeTxFeeBumpInnerSuccess {
			res = xdr.TransactionResult{
				Result: xdr.TransactionResultResult{
					Code: code,
					InnerResultPair: &xdr.InnerTransactionResultPair{
						TransactionHash: txHash,
						Result: xdr.InnerTransactionResult{
							Result: xdr.InnerTransactionResultResult{
								Code:    xdr.TransactionResultCodeTxSuccess,
								Results: &[]xdr.OperationResult{},
							},
						},
					},
				},
			}
		} else {
			res = xdr.TransactionResult{
				Result: xdr.TransactionResultResult{
					Code:    code,
					Results: &[]xdr.OperationResult{},
				},
			}
		}

		metas = append(metas, xdr.TransactionResultMeta{
			Result: xdr.TransactionResultPair{
				TransactionHash: txHash,
				Result:          res,
			},
			TxApplyProcessing: xdr.TransactionMeta{
				V:          0,
				Operations: &[]xdr.OperationMeta{},
			},
		})
	}

	var components []xdr.TxSetComponent
	if len(txs) > 0 {
		components = []xdr.TxSetComponent{
			{
				Type: xdr.TxSetComponentTypeTxsetCompTxsMaybeDiscountedFee,
				TxsMaybeDiscountedFee: &xdr.TxSetComponentTxsMaybeDiscountedFee{
					Txs: txs,
				},
			},
		}
	}

	lcm := xdr.LedgerCloseMeta{
		V: 1,
		V1: &xdr.LedgerCloseMetaV1{
			LedgerHeader: xdr.LedgerHeaderHistoryEntry{
				Hash: h,
				Header: xdr.LedgerHeader{
					LedgerVersion:      xdr.Uint32(protocol),
					PreviousLedgerHash: prev,
					LedgerSeq:          xdr.Uint32(seq),
					ScpValue: xdr.StellarValue{
						CloseTime: xdr.TimePoint(1700000200),
					},
				},
			},
			TxSet: xdr.GeneralizedTransactionSet{
				V: 1,
				V1TxSet: &xdr.TransactionSetV1{
					PreviousLedgerHash: prev,
					Phases: []xdr.TransactionPhase{
						{
							V:            0,
							V0Components: &components,
						},
					},
				},
			},
			TxProcessing: metas,
		},
	}
	b, err := lcm.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal v1 lcm: %v", err)
	}
	return b
}

func makeSyntheticLedgerV2ParallelXDR(t *testing.T, seq, protocol uint32) []byte {
	t.Helper()
	var h, prev, h1, h2 xdr.Hash
	h[0] = 0x12
	prev[0] = 0x07
	h1[0] = 0x41
	h2[0] = 0x42
	var src xdr.MuxedAccount
	src.Type = xdr.CryptoKeyTypeKeyTypeEd25519
	var pk xdr.Uint256
	pk[0] = 0x35
	src.Ed25519 = &pk

	tx1 := xdr.TransactionEnvelope{
		Type: xdr.EnvelopeTypeEnvelopeTypeTx,
		V1: &xdr.TransactionV1Envelope{
			Tx: xdr.Transaction{SourceAccount: src, Fee: 100, SeqNum: 1},
		},
	}
	tx2 := xdr.TransactionEnvelope{
		Type: xdr.EnvelopeTypeEnvelopeTypeTx,
		V1: &xdr.TransactionV1Envelope{
			Tx: xdr.Transaction{SourceAccount: src, Fee: 100, SeqNum: 2},
		},
	}

	parallel := xdr.ParallelTxsComponent{
		ExecutionStages: []xdr.ParallelTxExecutionStage{
			{
				{tx1},
			},
			{
				{tx2},
			},
		},
	}

	lcm := xdr.LedgerCloseMeta{
		V: 2,
		V2: &xdr.LedgerCloseMetaV2{
			LedgerHeader: xdr.LedgerHeaderHistoryEntry{
				Hash: h,
				Header: xdr.LedgerHeader{
					LedgerVersion:      xdr.Uint32(protocol),
					PreviousLedgerHash: prev,
					LedgerSeq:          xdr.Uint32(seq),
					ScpValue: xdr.StellarValue{
						CloseTime: xdr.TimePoint(1700000300),
					},
				},
			},
			TxSet: xdr.GeneralizedTransactionSet{
				V: 1,
				V1TxSet: &xdr.TransactionSetV1{
					PreviousLedgerHash: prev,
					Phases: []xdr.TransactionPhase{
						{
							V:                    1,
							ParallelTxsComponent: &parallel,
						},
					},
				},
			},
			TxProcessing: []xdr.TransactionResultMetaV1{
				{
					Result: xdr.TransactionResultPair{
						TransactionHash: h1,
						Result: xdr.TransactionResult{
							Result: xdr.TransactionResultResult{
								Code:    xdr.TransactionResultCodeTxSuccess,
								Results: &[]xdr.OperationResult{},
							},
						},
					},
					TxApplyProcessing: xdr.TransactionMeta{
						V:          0,
						Operations: &[]xdr.OperationMeta{},
					},
				},
				{
					Result: xdr.TransactionResultPair{
						TransactionHash: h2,
						Result: xdr.TransactionResult{
							Result: xdr.TransactionResultResult{
								Code:    xdr.TransactionResultCodeTxFailed,
								Results: &[]xdr.OperationResult{},
							},
						},
					},
					TxApplyProcessing: xdr.TransactionMeta{
						V:          0,
						Operations: &[]xdr.OperationMeta{},
					},
				},
			},
		},
	}
	b, err := lcm.MarshalBinary()
	if err != nil {
		t.Fatalf("marshal v2 lcm: %v", err)
	}
	return b
}

func TestWorker_RunJSXDR(t *testing.T) {
	variants := []struct {
		name string
		xdr  []byte
		seq  uint32
	}{
		{name: "v0", xdr: makeSyntheticLedgerV0XDR(t, 100, 21), seq: 100},
		{name: "v1", xdr: makeSyntheticLedgerV1WithCountsXDR(t, 101, 22, 3, true), seq: 101},
		{name: "v2", xdr: makeSyntheticLedgerV2ParallelXDR(t, 102, 23), seq: 102},
	}

	for _, tc := range variants {
		t.Run(tc.name, func(t *testing.T) {
			manifestPath, inputRoot, relObjPath, outDir, _ := makeSyntheticCorpusAndManifest(t, tc.xdr, tc.seq)
			cfg := runConfig{
				ManifestPath:      manifestPath,
				InputRoot:         inputRoot,
				InputObject:       relObjPath,
				OutputDir:         outDir,
				AdapterID:         adapter.AdapterIDJSXDR,
				JSONOutput:        true,
				TimeoutMs:         adapter.DefaultTimeoutMs,
				MaxInputBytes:     adapter.MaxInputBytes,
				MaxOutputBytes:    adapter.MaxOutputBytes,
				adapterBinaryPath: testGoIngestBin,
			}

			reportBytes, exitCode, err := executeRun(context.Background(), cfg, discardLogger())
			if err != nil {
				t.Fatalf("executeRun(js-xdr) failed: %v", err)
			}
			if exitCode != exitOK {
				t.Fatalf("exitCode = %d, want %d", exitCode, exitOK)
			}

			var rep evidence.Manifest
			if err := json.Unmarshal(reportBytes, &rep); err != nil {
				t.Fatalf("unmarshal report: %v", err)
			}
			if rep.Adapter.AdapterID != adapter.AdapterIDJSXDR {
				t.Fatalf("adapter.adapter_id = %q, want %q", rep.Adapter.AdapterID, adapter.AdapterIDJSXDR)
			}
			if rep.Run.Outcome == nil || *rep.Run.Outcome != domain.RunOutcomePass {
				t.Fatalf("outcome = %v, want pass", rep.Run.Outcome)
			}
			if _, err := evidence.VerifyBundle(outDir, rep.RunID); err != nil {
				t.Fatalf("VerifyBundle(%s): %v", rep.RunID, err)
			}
		})
	}
}

func TestWorker_RunUnknownAdapterRejected(t *testing.T) {
	xdrBytes := makeSyntheticLedgerV1WithCountsXDR(t, 100, 22, 1, false)
	manifestPath, inputRoot, relObjPath, outDir, _ := makeSyntheticCorpusAndManifest(t, xdrBytes, 100)
	cfg := runConfig{
		ManifestPath:      manifestPath,
		InputRoot:         inputRoot,
		InputObject:       relObjPath,
		OutputDir:         outDir,
		AdapterID:         "unknown-adapter",
		JSONOutput:        true,
		TimeoutMs:         15000,
		MaxInputBytes:     adapter.MaxInputBytes,
		MaxOutputBytes:    adapter.MaxOutputBytes,
		adapterBinaryPath: testGoIngestBin,
	}

	_, exitCode, err := executeRun(context.Background(), cfg, discardLogger())
	if err == nil {
		t.Fatal("expected error for unknown adapter")
	}
	if exitCode != exitAdapterError {
		t.Fatalf("exitCode = %d, want %d", exitCode, exitAdapterError)
	}
}

func TestWorker_CompareParityAcrossXDRVariants(t *testing.T) {
	cases := []struct {
		name              string
		xdr               []byte
		seq               uint32
		wantTruncated     bool
		wantHashLen       int
		wantTotalTxs      uint32
		wantSuccessfulTxs uint32
		wantFailedTxs     uint32
	}{
		{
			name:              "V0_single_tx",
			xdr:               makeSyntheticLedgerV0XDR(t, 200, 21),
			seq:               200,
			wantTruncated:     false,
			wantHashLen:       1,
			wantTotalTxs:      1,
			wantSuccessfulTxs: 1,
			wantFailedTxs:     0,
		},
		{
			name:              "V1_fee_bump_and_failed_tx",
			xdr:               makeSyntheticLedgerV1WithCountsXDR(t, 201, 22, 3, true),
			seq:               201,
			wantTruncated:     false,
			wantHashLen:       3,
			wantTotalTxs:      3,
			wantSuccessfulTxs: 2,
			wantFailedTxs:     1,
		},
		{
			name:              "V2_parallel_tx_phases",
			xdr:               makeSyntheticLedgerV2ParallelXDR(t, 202, 23),
			seq:               202,
			wantTruncated:     false,
			wantHashLen:       2,
			wantTotalTxs:      2,
			wantSuccessfulTxs: 1,
			wantFailedTxs:     1,
		},
		{
			name:              "V1_empty_tx_set",
			xdr:               makeSyntheticLedgerV1WithCountsXDR(t, 203, 22, 0, false),
			seq:               203,
			wantTruncated:     false,
			wantHashLen:       0,
			wantTotalTxs:      0,
			wantSuccessfulTxs: 0,
			wantFailedTxs:     0,
		},
		{
			name:              "V1_exact_256_txs",
			xdr:               makeSyntheticLedgerV1WithCountsXDR(t, 204, 22, 256, false),
			seq:               204,
			wantTruncated:     false,
			wantHashLen:       256,
			wantTotalTxs:      256,
			wantSuccessfulTxs: 256,
			wantFailedTxs:     0,
		},
		{
			name:              "V1_truncated_257_txs",
			xdr:               makeSyntheticLedgerV1WithCountsXDR(t, 205, 22, 257, false),
			seq:               205,
			wantTruncated:     true,
			wantHashLen:       256,
			wantTotalTxs:      257,
			wantSuccessfulTxs: 257,
			wantFailedTxs:     0,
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
				JSONOutput:        true,
				TimeoutMs:         adapter.DefaultTimeoutMs,
				MaxInputBytes:     adapter.MaxInputBytes,
				MaxOutputBytes:    adapter.MaxOutputBytes,
				adapterBinaryPath: testGoIngestBin,
			}

			cmpBytes, exitCode, err := executeCompare(context.Background(), cfg, discardLogger())
			if err != nil {
				t.Fatalf("executeCompare failed: %v", err)
			}
			if exitCode != exitOK {
				t.Fatalf("exitCode = %d, want %d", exitCode, exitOK)
			}

			report, err := evidence.DecodeAndValidateComparisonReportV2(cmpBytes)
			if err != nil {
				t.Fatalf("DecodeAndValidateComparisonReportV2: %v", err)
			}
			if report.Status != evidence.ComparisonStatusMatch {
				t.Fatalf("status = %q, want %q (diffs=%v)", report.Status, evidence.ComparisonStatusMatch, report.Discrepancies)
			}
			if len(report.Discrepancies) != 0 {
				t.Fatalf("discrepancies = %d, want 0", len(report.Discrepancies))
			}
			if len(report.Runs) != 3 {
				t.Fatalf("runs = %d, want 3", len(report.Runs))
			}
			for i, r := range report.Runs {
				if r.ProjectionSHA256 == nil {
					t.Fatalf("run %d (%s) missing projection hash", i, r.AdapterID)
				}
				if *r.ProjectionSHA256 != *report.Runs[0].ProjectionSHA256 {
					t.Fatalf("canonical projection hash mismatch: %s=%s vs %s=%s",
						report.Runs[0].AdapterID, *report.Runs[0].ProjectionSHA256, r.AdapterID, *r.ProjectionSHA256)
				}
			}

			if _, err := evidence.VerifyComparisonReport(outDir, report.ComparisonID); err != nil {
				t.Fatalf("VerifyComparisonReport: %v", err)
			}

			// Verify projection artifact matches expected transaction counts and truncation.
			projPath := filepath.Join(outDir, report.Runs[1].RunID, "artifacts", "semantic-projection.json")
			projRaw, err := os.ReadFile(projPath)
			if err != nil {
				t.Fatalf("read js semantic-projection.json: %v", err)
			}
			proj, err := adapter.ParseLedgerSemanticProjection(projRaw)
			if err != nil {
				t.Fatalf("parse js semantic-projection.json: %v", err)
			}
			if proj.Transactions.Total != tc.wantTotalTxs ||
				proj.Transactions.Successful != tc.wantSuccessfulTxs ||
				proj.Transactions.Failed != tc.wantFailedTxs ||
				proj.Transactions.HashesTruncated != tc.wantTruncated ||
				len(proj.Transactions.Hashes) != tc.wantHashLen {
				t.Fatalf("unexpected projection tx summary: %+v (hashes=%d)", proj.Transactions, len(proj.Transactions.Hashes))
			}
		})
	}
}

func TestWorker_CompareDetectsDeliberateDiscrepancy(t *testing.T) {
	xdrBytes := makeSyntheticLedgerV1WithCountsXDR(t, 100, 22, 1, false)
	manifestPath, inputRoot, relObjPath, outDir, _ := makeSyntheticCorpusAndManifest(t, xdrBytes, 100)

	// Fake go-ingest returns sequence 999 while real js-xdr decodes sequence 100.
	alteredProj := `{
		"projection_version":"1",
		"xdr_type":"LedgerCloseMeta",
		"outer_variant":1,
		"ledger":{
			"sequence":999,
			"protocol_version":22,
			"close_time_unix":1700000000,
			"ledger_hash":"1100000000000000000000000000000000000000000000000000000000000000",
			"previous_ledger_hash":"0000000000000000000000000000000000000000000000000000000000000000"
		},
		"transactions":{
			"total":1,
			"successful":1,
			"failed":0,
			"hashes":["2200000000000000000000000000000000000000000000000000000000000000"],
			"hashes_truncated":false
		}
	}`
	alteredGoBin := buildTestAdapterWithCustomProjection(t, alteredProj)

	cfg := runConfig{
		ManifestPath:      manifestPath,
		InputRoot:         inputRoot,
		InputObject:       relObjPath,
		OutputDir:         outDir,
		JSONOutput:        true,
		TimeoutMs:         15000,
		MaxInputBytes:     adapter.MaxInputBytes,
		MaxOutputBytes:    adapter.MaxOutputBytes,
		adapterBinaryPath: alteredGoBin,
	}

	cmpBytes, exitCode, err := executeCompare(context.Background(), cfg, discardLogger())
	if err != nil {
		t.Fatalf("executeCompare failed: %v", err)
	}
	if exitCode != exitAssertionFailure {
		t.Fatalf("exitCode = %d, want %d", exitCode, exitAssertionFailure)
	}

	report, err := evidence.DecodeAndValidateComparisonReportV2(cmpBytes)
	if err != nil {
		t.Fatalf("DecodeAndValidateComparisonReportV2: %v", err)
	}
	if report.Status != evidence.ComparisonStatusMismatch {
		t.Fatalf("status = %q, want %q", report.Status, evidence.ComparisonStatusMismatch)
	}

	foundSeqDiff := false
	for _, d := range report.Discrepancies {
		if d.Path == "$.ledger.sequence" {
			foundSeqDiff = true
		}
	}
	if !foundSeqDiff {
		t.Fatalf("expected $.ledger.sequence discrepancy, got %+v", report.Discrepancies)
	}

	if _, err := evidence.VerifyComparisonReport(outDir, report.ComparisonID); err != nil {
		t.Fatalf("VerifyComparisonReport: %v", err)
	}
}

func TestWorker_ComparePartialFailurePreservesSuccessEvidence(t *testing.T) {
	xdrBytes := makeSyntheticLedgerV1WithCountsXDR(t, 100, 22, 1, false)
	manifestPath, inputRoot, relObjPath, outDir, _ := makeSyntheticCorpusAndManifest(t, xdrBytes, 100)

	// Use a js script that exits with failure so go-ingest succeeds and js-xdr fails.
	failScript := filepath.Join(t.TempDir(), "fail-adapter.js")
	if err := os.WriteFile(failScript, []byte("process.exit(2);\n"), 0o644); err != nil {
		t.Fatalf("write fail script: %v", err)
	}

	cfg := runConfig{
		ManifestPath:        manifestPath,
		InputRoot:           inputRoot,
		InputObject:         relObjPath,
		OutputDir:           outDir,
		JSONOutput:          true,
		TimeoutMs:           15000,
		MaxInputBytes:       adapter.MaxInputBytes,
		MaxOutputBytes:      adapter.MaxOutputBytes,
		adapterBinaryPath:   testGoIngestBin,
		jsAdapterScriptPath: failScript,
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
	if report.Runs[0].RunState != domain.RunStateCompleted {
		t.Fatalf("go-ingest state = %q, want completed", report.Runs[0].RunState)
	}
	if report.Runs[1].RunState != domain.RunStateFailed {
		t.Fatalf("js-xdr state = %q, want failed", report.Runs[1].RunState)
	}
	if report.Runs[2].RunState != domain.RunStateCompleted {
		t.Fatalf("rust-xdr state = %q, want completed", report.Runs[2].RunState)
	}
	if _, err := evidence.VerifyBundle(outDir, report.Runs[0].RunID); err != nil {
		t.Fatalf("VerifyBundle(go-ingest %s): %v", report.Runs[0].RunID, err)
	}
	if _, err := evidence.VerifyBundle(outDir, report.Runs[2].RunID); err != nil {
		t.Fatalf("VerifyBundle(rust-xdr %s): %v", report.Runs[2].RunID, err)
	}
}

func TestWorker_RunRustXDR(t *testing.T) {
	variants := []struct {
		name string
		xdr  []byte
		seq  uint32
	}{
		{name: "v0", xdr: makeSyntheticLedgerV0XDR(t, 100, 21), seq: 100},
		{name: "v1", xdr: makeSyntheticLedgerV1WithCountsXDR(t, 101, 22, 3, true), seq: 101},
		{name: "v2", xdr: makeSyntheticLedgerV2ParallelXDR(t, 102, 23), seq: 102},
	}

	for _, tc := range variants {
		t.Run(tc.name, func(t *testing.T) {
			manifestPath, inputRoot, relObjPath, outDir, _ := makeSyntheticCorpusAndManifest(t, tc.xdr, tc.seq)
			cfg := runConfig{
				ManifestPath:      manifestPath,
				InputRoot:         inputRoot,
				InputObject:       relObjPath,
				OutputDir:         outDir,
				AdapterID:         adapter.AdapterIDRustXDR,
				JSONOutput:        true,
				TimeoutMs:         adapter.DefaultTimeoutMs,
				MaxInputBytes:     adapter.MaxInputBytes,
				MaxOutputBytes:    adapter.MaxOutputBytes,
				adapterBinaryPath: testGoIngestBin,
			}

			reportBytes, exitCode, err := executeRun(context.Background(), cfg, discardLogger())
			if err != nil {
				t.Fatalf("executeRun(rust-xdr) failed: %v", err)
			}
			if exitCode != exitOK {
				t.Fatalf("exitCode = %d, want %d", exitCode, exitOK)
			}

			var rep evidence.Manifest
			if err := json.Unmarshal(reportBytes, &rep); err != nil {
				t.Fatalf("unmarshal report: %v", err)
			}
			if rep.Adapter.AdapterID != adapter.AdapterIDRustXDR {
				t.Fatalf("adapter.adapter_id = %q, want %q", rep.Adapter.AdapterID, adapter.AdapterIDRustXDR)
			}
			if rep.Run.Outcome == nil || *rep.Run.Outcome != domain.RunOutcomePass {
				t.Fatalf("outcome = %v, want pass", rep.Run.Outcome)
			}
			if _, err := evidence.VerifyBundle(outDir, rep.RunID); err != nil {
				t.Fatalf("VerifyBundle(%s): %v", rep.RunID, err)
			}
		})
	}
}

func TestWorker_CompareTwoWaySelectionAndUnknownAdapter(t *testing.T) {
	xdrBytes := makeSyntheticLedgerV1WithCountsXDR(t, 100, 22, 1, false)
	manifestPath, inputRoot, relObjPath, outDir, _ := makeSyntheticCorpusAndManifest(t, xdrBytes, 100)

	for _, selection := range []string{"go-ingest,js-xdr", "go-ingest,rust-xdr"} {
		t.Run(selection, func(t *testing.T) {
			cfg := runConfig{
				ManifestPath:      manifestPath,
				InputRoot:         inputRoot,
				InputObject:       relObjPath,
				OutputDir:         outDir,
				CompareAdapters:   selection,
				JSONOutput:        true,
				TimeoutMs:         adapter.DefaultTimeoutMs,
				MaxInputBytes:     adapter.MaxInputBytes,
				MaxOutputBytes:    adapter.MaxOutputBytes,
				adapterBinaryPath: testGoIngestBin,
			}
			cmpBytes, exitCode, err := executeCompare(context.Background(), cfg, discardLogger())
			if err != nil || exitCode != exitOK {
				t.Fatalf("executeCompare(%s) failed: exitCode=%d err=%v", selection, exitCode, err)
			}
			rep, err := evidence.DecodeAndValidateComparisonReportV2(cmpBytes)
			if err != nil {
				t.Fatalf("DecodeAndValidateComparisonReportV2: %v", err)
			}
			if len(rep.Runs) != 2 || rep.Status != evidence.ComparisonStatusMatch {
				t.Fatalf("unexpected 2-way result: runs=%d status=%s", len(rep.Runs), rep.Status)
			}
		})
	}

	t.Run("rejects_unknown_adapter_in_selection", func(t *testing.T) {
		cfg := runConfig{
			ManifestPath:      manifestPath,
			InputRoot:         inputRoot,
			InputObject:       relObjPath,
			OutputDir:         outDir,
			CompareAdapters:   "go-ingest,unknown-sdk",
			JSONOutput:        true,
			TimeoutMs:         15000,
			MaxInputBytes:     adapter.MaxInputBytes,
			MaxOutputBytes:    adapter.MaxOutputBytes,
			adapterBinaryPath: testGoIngestBin,
		}
		_, exitCode, err := executeCompare(context.Background(), cfg, discardLogger())
		if err == nil || exitCode != exitAdapterError {
			t.Fatalf("expected exitAdapterError (%d), got exitCode=%d err=%v", exitAdapterError, exitCode, err)
		}
	})
}

func TestWorker_CompareSecurityCannotOverrideNodeOrEnv(t *testing.T) {
	xdrBytes := makeSyntheticLedgerV1WithCountsXDR(t, 100, 22, 1, false)
	manifestPath, inputRoot, relObjPath, outDir, _ := makeSyntheticCorpusAndManifest(t, xdrBytes, 100)

	// 1. CLI rejects arbitrary --node or --script flags.
	var stdout, stderr bytes.Buffer
	code := run([]string{
		"compare",
		"--manifest", manifestPath,
		"--input-root", inputRoot,
		"--input", relObjPath,
		"--output-dir", outDir,
		"--node", "/bin/sh",
	}, &stdout, &stderr)
	if code != exitUsageError {
		t.Fatalf("expected exitUsageError (%d) for --node flag, got %d", exitUsageError, code)
	}

	// 2. Hostile NODE_OPTIONS in parent environment is stripped by ProcessRunner.
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// Copy go-ingest-adapter next to testWorkerBin so resolveCoLocatedAdapterBinary works.
	cmd := exec.CommandContext(ctx, testWorkerBin,
		"compare",
		"--manifest", manifestPath,
		"--input-root", inputRoot,
		"--input", relObjPath,
		"--output-dir", outDir,
		"--json",
	)
	cmd.Env = append(os.Environ(), "NODE_OPTIONS=--require=/nonexistent/evil.js")
	var cmdStdout, cmdStderr bytes.Buffer
	cmd.Stdout = &cmdStdout
	cmd.Stderr = &cmdStderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("workbench-worker compare with hostile NODE_OPTIONS failed: %v\nstdout: %s\nstderr: %s",
			err, cmdStdout.String(), cmdStderr.String())
	}
	report, err := evidence.DecodeAndValidateComparisonReportV2(cmdStdout.Bytes())
	if err != nil {
		t.Fatalf("DecodeAndValidateComparisonReportV2: %v\nstdout: %s", err, cmdStdout.String())
	}
	if report.Status != evidence.ComparisonStatusMatch {
		t.Fatalf("status = %q, want match", report.Status)
	}
}
