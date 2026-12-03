package goingest

import (
	"bytes"
	"errors"
	"testing"

	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/adapter"
	"github.com/stellar/go-stellar-sdk/xdr"
)

func makeBoundaryLCM(t *testing.T, outerV int32, count int) *DecodedLedgerMeta {
	t.Helper()

	var key xdr.Uint256
	key[0] = 0x01
	env := xdr.TransactionEnvelope{
		Type: xdr.EnvelopeTypeEnvelopeTypeTxV0,
		V0: &xdr.TransactionV0Envelope{
			Tx: xdr.TransactionV0{
				SourceAccountEd25519: key,
				Operations: []xdr.Operation{{
					Body: xdr.OperationBody{
						Type: xdr.OperationTypePayment,
						PaymentOp: &xdr.PaymentOp{
							Destination: xdr.MuxedAccount{Type: xdr.CryptoKeyTypeKeyTypeEd25519, Ed25519: &key},
							Asset:       xdr.Asset{Type: xdr.AssetTypeAssetTypeNative},
							Amount:      10,
						},
					},
				}},
			},
		},
	}
	res := xdr.TransactionResult{
		Result: xdr.TransactionResultResult{
			Code: xdr.TransactionResultCodeTxSuccess,
			Results: &[]xdr.OperationResult{{
				Code: xdr.OperationResultCodeOpInner,
				Tr: &xdr.OperationResultTr{
					Type:          xdr.OperationTypePayment,
					PaymentResult: &xdr.PaymentResult{Code: xdr.PaymentResultCodePaymentSuccess},
				},
			}},
		},
	}
	opsMeta := []xdr.OperationMeta{{}}
	opsMetaV2 := []xdr.OperationMetaV2{{}}

	var lcm xdr.LedgerCloseMeta
	switch outerV {
	case 0:
		envs := make([]xdr.TransactionEnvelope, count)
		procs := make([]xdr.TransactionResultMeta, count)
		for i := 0; i < count; i++ {
			var h xdr.Hash
			h[0] = byte(i + 1)
			envs[i] = env
			procs[i] = xdr.TransactionResultMeta{
				Result:            xdr.TransactionResultPair{TransactionHash: h, Result: res},
				TxApplyProcessing: xdr.TransactionMeta{V: 0, Operations: &opsMeta},
			}
		}
		lcm = xdr.LedgerCloseMeta{
			V: 0,
			V0: &xdr.LedgerCloseMetaV0{
				LedgerHeader: xdr.LedgerHeaderHistoryEntry{Header: xdr.LedgerHeader{LedgerSeq: 100, LedgerVersion: 12}},
				TxSet:        xdr.TransactionSet{Txs: envs},
				TxProcessing: procs,
			},
		}
	case 1:
		envs := make([]xdr.TransactionEnvelope, count)
		procs := make([]xdr.TransactionResultMeta, count)
		for i := 0; i < count; i++ {
			var h xdr.Hash
			h[0] = byte(i + 1)
			envs[i] = env
			procs[i] = xdr.TransactionResultMeta{
				Result:            xdr.TransactionResultPair{TransactionHash: h, Result: res},
				TxApplyProcessing: xdr.TransactionMeta{V: 3, V3: &xdr.TransactionMetaV3{Operations: opsMeta}},
			}
		}
		lcm = xdr.LedgerCloseMeta{
			V: 1,
			V1: &xdr.LedgerCloseMetaV1{
				LedgerHeader: xdr.LedgerHeaderHistoryEntry{Header: xdr.LedgerHeader{LedgerSeq: 200, LedgerVersion: 20}},
				TxSet: xdr.GeneralizedTransactionSet{
					V: 1,
					V1TxSet: &xdr.TransactionSetV1{
						Phases: []xdr.TransactionPhase{{
							V: 0,
							V0Components: &[]xdr.TxSetComponent{{
								Type:                  xdr.TxSetComponentTypeTxsetCompTxsMaybeDiscountedFee,
								TxsMaybeDiscountedFee: &xdr.TxSetComponentTxsMaybeDiscountedFee{Txs: envs},
							}},
						}},
					},
				},
				TxProcessing: procs,
			},
		}
	case 2:
		envs := make([]xdr.TransactionEnvelope, count)
		procs := make([]xdr.TransactionResultMetaV1, count)
		for i := 0; i < count; i++ {
			var h xdr.Hash
			h[0] = byte(i + 1)
			envs[i] = env
			procs[i] = xdr.TransactionResultMetaV1{
				Result:            xdr.TransactionResultPair{TransactionHash: h, Result: res},
				TxApplyProcessing: xdr.TransactionMeta{V: 4, V4: &xdr.TransactionMetaV4{Operations: opsMetaV2}},
			}
		}
		lcm = xdr.LedgerCloseMeta{
			V: 2,
			V2: &xdr.LedgerCloseMetaV2{
				LedgerHeader: xdr.LedgerHeaderHistoryEntry{Header: xdr.LedgerHeader{LedgerSeq: 300, LedgerVersion: 30}},
				TxSet: xdr.GeneralizedTransactionSet{
					V: 1,
					V1TxSet: &xdr.TransactionSetV1{
						Phases: []xdr.TransactionPhase{{
							V: 1,
							ParallelTxsComponent: &xdr.ParallelTxsComponent{
								ExecutionStages: []xdr.ParallelTxExecutionStage{{envs}},
							},
						}},
					},
				},
				TxProcessing: procs,
			},
		}
	default:
		t.Fatalf("unsupported test outerV=%d", outerV)
	}

	var buf bytes.Buffer
	if _, err := xdr.Marshal(&buf, lcm); err != nil {
		t.Fatalf("xdr.Marshal(V%d, %d): %v", outerV, count, err)
	}
	decoded, err := DecodeLedgerCloseMeta(buf.Bytes())
	if err != nil {
		t.Fatalf("DecodeLedgerCloseMeta(V%d, %d): %v", outerV, count, err)
	}
	return decoded
}

func TestBuildOperationProjection_BoundedTxCountBeforeSummaryTraversal(t *testing.T) {
	for _, outerV := range []int32{0, 1, 2} {
		// Exactly 32 transactions: accepted, and summary traversal runs once.
		traversalCalls := 0
		onOperationSummaryTraversal = func() { traversalCalls++ }
		decoded32 := makeBoundaryLCM(t, outerV, adapter.MaxProjectedOperationTxs)
		proj32, err := BuildOperationProjection(decoded32)
		onOperationSummaryTraversal = nil
		if err != nil {
			t.Fatalf("V%d count=32 failed unexpectedly: %v", outerV, err)
		}
		if traversalCalls != 1 {
			t.Fatalf("V%d count=32 expected 1 summary traversal, got %d", outerV, traversalCalls)
		}
		if proj32.TxSetSummary.EnvelopeCount != 32 || len(proj32.TxProcessing) != 32 {
			t.Fatalf("V%d count=32 unexpected counts: env=%d proc=%d",
				outerV, proj32.TxSetSummary.EnvelopeCount, len(proj32.TxProcessing))
		}

		// 33 transactions: rejected BEFORE operation-summary traversal.
		traversalCalls = 0
		onOperationSummaryTraversal = func() { traversalCalls++ }
		decoded33 := makeBoundaryLCM(t, outerV, adapter.MaxProjectedOperationTxs+1)
		_, err = BuildOperationProjection(decoded33)
		onOperationSummaryTraversal = nil
		if !errors.Is(err, ErrProjectionLimitExceeded) {
			t.Fatalf("V%d count=33 expected ErrProjectionLimitExceeded, got %v", outerV, err)
		}
		var ge *Error
		if !errors.As(err, &ge) || ge.Code != "projection_limit_exceeded" {
			t.Fatalf("V%d count=33 expected code projection_limit_exceeded, got %v", outerV, err)
		}
		if traversalCalls != 0 {
			t.Fatalf("V%d count=33 traversed summary %d times; expected 0 (early rejection)", outerV, traversalCalls)
		}
	}
}
