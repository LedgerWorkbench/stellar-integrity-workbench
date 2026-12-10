package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stellar/go-stellar-sdk/xdr"

	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/adapter"
)

func TestExecuteIngest_DecodeLedgerOperationsAndMetaRegression(t *testing.T) {
	lcm := xdr.LedgerCloseMeta{
		V: 2,
		V2: &xdr.LedgerCloseMetaV2{
			LedgerHeader: xdr.LedgerHeaderHistoryEntry{
				Header: xdr.LedgerHeader{LedgerSeq: 777, LedgerVersion: 30},
			},
			TxSet: xdr.GeneralizedTransactionSet{
				V: 1,
				V1TxSet: &xdr.TransactionSetV1{
					Phases: []xdr.TransactionPhase{{
						V: 0,
						V0Components: &[]xdr.TxSetComponent{{
							Type:                  xdr.TxSetComponentTypeTxsetCompTxsMaybeDiscountedFee,
							TxsMaybeDiscountedFee: &xdr.TxSetComponentTxsMaybeDiscountedFee{Txs: []xdr.TransactionEnvelope{}},
						}},
					}},
				},
			},
		},
	}
	var buf bytes.Buffer
	if _, err := xdr.Marshal(&buf, lcm); err != nil {
		t.Fatalf("marshal: %v", err)
	}
	sum := sha256.Sum256(buf.Bytes())
	shaHex := hex.EncodeToString(sum[:])

	inPath := filepath.Join(t.TempDir(), "lcm.xdr")
	if err := os.WriteFile(inPath, buf.Bytes(), 0o400); err != nil {
		t.Fatalf("write input: %v", err)
	}

	logger := slog.New(slog.NewJSONHandler(io.Discard, nil))

	// 1. decode_ledger_operations succeeds and emits ops-1
	reqOps := &adapter.Request{
		SchemaVersion: adapter.ProtocolVersion,
		RunID:         "run_ops_1",
		CaseID:        "case_ops_1",
		Operation:     adapter.OperationDecodeLedgerOperations,
		InputPath:     inPath,
		InputFormat:   adapter.InputFormatLedgerCloseMeta,
		InputSHA256:   shaHex,
		Target:        adapter.RequestTarget{AdapterID: adapter.AdapterIDGoIngest, AdapterVersion: version, SDKVersion: adapter.PinnedGoSDKVersion},
		Limits:        adapter.RequestLimits{TimeoutMs: 10000, MaxInputBytes: 1048576, MaxOutputBytes: 1048576},
	}
	resOps := executeIngest(reqOps, time.Now(), logger, context.Background())
	if resOps.Execution.Status != adapter.ExecutionStatusCompleted || resOps.Decode.Status != adapter.DecodeStatusSuccess || resOps.SemanticProjection == nil {
		t.Fatalf("expected decode_ledger_operations success, got %+v", resOps)
	}
	parsedOps, err := adapter.ParseOperationSemanticProjection(*resOps.SemanticProjection)
	if err != nil {
		t.Fatalf("ParseOperationSemanticProjection: %v", err)
	}
	if parsedOps.ProjectionVersion != "ops-1" || parsedOps.Ledger.Sequence != 777 {
		t.Fatalf("unexpected ops-1 projection: %+v", parsedOps)
	}

	// 2. Regression: decode_ledger_meta still emits frozen projection v1
	reqMeta := *reqOps
	reqMeta.RunID = "run_meta_1"
	reqMeta.Operation = adapter.OperationDecodeLedgerMeta
	resMeta := executeIngest(&reqMeta, time.Now(), logger, context.Background())
	if resMeta.Execution.Status != adapter.ExecutionStatusCompleted || resMeta.Decode.Status != adapter.DecodeStatusSuccess || resMeta.SemanticProjection == nil {
		t.Fatalf("expected decode_ledger_meta success, got %+v", resMeta)
	}
	var v1 adapter.LedgerSemanticProjection
	if err := json.Unmarshal(*resMeta.SemanticProjection, &v1); err != nil {
		t.Fatalf("unmarshal v1: %v", err)
	}
	if v1.ProjectionVersion != "1" || v1.Ledger.Sequence != 777 {
		t.Fatalf("unexpected v1 projection: %+v", v1)
	}

	// 3. Unknown outer discriminant -> unsupported_type
	badBytes := []byte{0, 0, 0, 99, 0, 0, 0, 0}
	badSum := sha256.Sum256(badBytes)
	badPath := filepath.Join(t.TempDir(), "bad_outer.xdr")
	_ = os.WriteFile(badPath, badBytes, 0o400)
	reqBadOuter := *reqOps
	reqBadOuter.InputPath = badPath
	reqBadOuter.InputSHA256 = hex.EncodeToString(badSum[:])
	resBadOuter := executeIngest(&reqBadOuter, time.Now(), logger, context.Background())
	if resBadOuter.Decode.Status != adapter.DecodeStatusUnsupportedType || resBadOuter.SemanticProjection != nil {
		t.Fatalf("expected unsupported_type for unknown outer variant, got %+v", resBadOuter)
	}

	// 4. Truncated/malformed input -> invalid_input
	truncBytes := []byte{0, 0, 0, 2, 1, 2}
	truncSum := sha256.Sum256(truncBytes)
	truncPath := filepath.Join(t.TempDir(), "trunc.xdr")
	_ = os.WriteFile(truncPath, truncBytes, 0o400)
	reqTrunc := *reqOps
	reqTrunc.InputPath = truncPath
	reqTrunc.InputSHA256 = hex.EncodeToString(truncSum[:])
	resTrunc := executeIngest(&reqTrunc, time.Now(), logger, context.Background())
	if resTrunc.Decode.Status != adapter.DecodeStatusInvalidInput || resTrunc.SemanticProjection != nil {
		t.Fatalf("expected invalid_input for truncated body, got %+v", resTrunc)
	}
}
