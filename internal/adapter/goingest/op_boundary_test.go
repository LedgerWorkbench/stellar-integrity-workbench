package goingest

import (
	"bytes"
	"errors"
	"testing"

	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/adapter"
	"github.com/stellar/go-stellar-sdk/xdr"
)

func makeBoundaryLCM(t *testing.T, outerV int32, count int) *DecodedLedgerMeta {
	return makeBoundaryLCMWithCounts(t, outerV, count, count)
}

func makeBoundaryLCMWithCounts(t *testing.T, outerV int32, envCount, procCount int) *DecodedLedgerMeta {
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
		envs := make([]xdr.TransactionEnvelope, envCount)
		for i := 0; i < envCount; i++ {
			envs[i] = env
		}
		procs := make([]xdr.TransactionResultMeta, procCount)
		for i := 0; i < procCount; i++ {
			var h xdr.Hash
			h[0] = byte(i + 1)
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
		envs := make([]xdr.TransactionEnvelope, envCount)
		for i := 0; i < envCount; i++ {
			envs[i] = env
		}
		procs := make([]xdr.TransactionResultMeta, procCount)
		for i := 0; i < procCount; i++ {
			var h xdr.Hash
			h[0] = byte(i + 1)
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
		envs := make([]xdr.TransactionEnvelope, envCount)
		for i := 0; i < envCount; i++ {
			envs[i] = env
		}
		procs := make([]xdr.TransactionResultMetaV1, procCount)
		for i := 0; i < procCount; i++ {
			var h xdr.Hash
			h[0] = byte(i + 1)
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
		t.Fatalf("xdr.Marshal(V%d, %d, %d): %v", outerV, envCount, procCount, err)
	}
	if envCount != procCount {
		return &DecodedLedgerMeta{Meta: lcm, OuterVariant: outerV}
	}
	decoded, err := DecodeLedgerCloseMeta(buf.Bytes())
	if err != nil {
		t.Fatalf("DecodeLedgerCloseMeta(V%d, %d): %v", outerV, envCount, err)
	}
	return decoded
}

func TestBuildOperationProjection_BoundedTxCountBeforeSummaryTraversal(t *testing.T) {
	for _, outerV := range []int32{0, 1, 2} {
		// Exactly 32 transactions: accepted, and both summary and tx_processing traversals run once.
		summaryCalls := 0
		procCalls := 0
		obs := &opProjectionObserver{
			onSummaryStart:      func() { summaryCalls++ },
			onTxProcessingStart: func() { procCalls++ },
		}
		decoded32 := makeBoundaryLCM(t, outerV, adapter.MaxProjectedOperationTxs)
		proj32, err := buildOperationProjectionWithObserver(decoded32, obs)
		if err != nil {
			t.Fatalf("V%d count=32 failed unexpectedly: %v", outerV, err)
		}
		if summaryCalls != 1 || procCalls != 1 {
			t.Fatalf("V%d count=32 expected summary=1 proc=1, got summary=%d proc=%d", outerV, summaryCalls, procCalls)
		}
		if proj32.TxSetSummary.EnvelopeCount != 32 || len(proj32.TxProcessing) != 32 {
			t.Fatalf("V%d count=32 unexpected counts: env=%d proc=%d",
				outerV, proj32.TxSetSummary.EnvelopeCount, len(proj32.TxProcessing))
		}

		// More than 32 envelopes (40) in tx_set: countTxSetEnvelopes and buildTxSetSummary accept and report full count (not truncated).
		summaryCalls = 0
		decoded40 := makeBoundaryLCM(t, outerV, 40)
		envCount40, err := countTxSetEnvelopes(&decoded40.Meta)
		if err != nil {
			t.Fatalf("V%d countTxSetEnvelopes(40) failed: %v", outerV, err)
		}
		if envCount40 != 40 {
			t.Fatalf("V%d countTxSetEnvelopes(40) = %d, want 40", outerV, envCount40)
		}
		summary40, err := buildTxSetSummary(&decoded40.Meta, envCount40, obs)
		if err != nil {
			t.Fatalf("V%d buildTxSetSummary(40) failed: %v", outerV, err)
		}
		if summaryCalls != 1 || summary40.EnvelopeCount != 40 || summary40.EnvelopeTypeCounts.TxV0 != 40 {
			t.Fatalf("V%d buildTxSetSummary(40) unexpected: calls=%d env=%d tx_v0=%d",
				outerV, summaryCalls, summary40.EnvelopeCount, summary40.EnvelopeTypeCounts.TxV0)
		}

		// 33 processing entries: summary traversal runs, but tx_processing is rejected BEFORE allocating/projecting entries.
		summaryCalls = 0
		procCalls = 0
		decoded33 := makeBoundaryLCM(t, outerV, adapter.MaxProjectedOperationTxs+1)
		_, err = buildOperationProjectionWithObserver(decoded33, obs)
		if !errors.Is(err, ErrProjectionLimitExceeded) {
			t.Fatalf("V%d count=33 expected ErrProjectionLimitExceeded, got %v", outerV, err)
		}
		var ge *Error
		if !errors.As(err, &ge) || ge.Code != "projection_limit_exceeded" {
			t.Fatalf("V%d count=33 expected code projection_limit_exceeded, got %v", outerV, err)
		}
		if summaryCalls != 1 || procCalls != 0 {
			t.Fatalf("V%d count=33 expected summary=1 proc=0 (early tx_processing rejection), got summary=%d proc=%d",
				outerV, summaryCalls, procCalls)
		}

		// Direct buildTxProcessingEntries check: 32 accepted, 33 rejected before allocating or projecting entries.
		procCalls = 0
		if entries32, err := buildTxProcessingEntries(&decoded32.Meta, obs); err != nil || len(entries32) != 32 || procCalls != 1 {
			t.Fatalf("V%d buildTxProcessingEntries(32) failed: err=%v len=%d procCalls=%d",
				outerV, err, len(entries32), procCalls)
		}
		procCalls = 0
		_, err = buildTxProcessingEntries(&decoded33.Meta, obs)
		if !errors.Is(err, ErrProjectionLimitExceeded) {
			t.Fatalf("V%d buildTxProcessingEntries(33) expected ErrProjectionLimitExceeded, got %v", outerV, err)
		}
		if !errors.As(err, &ge) || ge.Code != "projection_limit_exceeded" {
			t.Fatalf("V%d buildTxProcessingEntries(33) expected code projection_limit_exceeded, got %v", outerV, err)
		}
		if procCalls != 0 {
			t.Fatalf("V%d buildTxProcessingEntries(33) entered projection %d times; expected 0", outerV, procCalls)
		}
	}
}
