package goingest_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/stellar/go-stellar-sdk/xdr"

	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/adapter"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/adapter/goingest"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/schemas"
)

func testHash(b byte) xdr.Hash {
	var h xdr.Hash
	for i := range h {
		h[i] = b
	}
	return h
}

func ed25519Muxed(b byte) xdr.MuxedAccount {
	var k xdr.Uint256
	k[0] = b
	return xdr.MuxedAccount{
		Type:    xdr.CryptoKeyTypeKeyTypeEd25519,
		Ed25519: &k,
	}
}

func muxedEd25519(b byte, id uint64) xdr.MuxedAccount {
	var k xdr.Uint256
	k[0] = b
	return xdr.MuxedAccount{
		Type: xdr.CryptoKeyTypeKeyTypeMuxedEd25519,
		Med25519: &xdr.MuxedAccountMed25519{
			Id:      xdr.Uint64(id),
			Ed25519: k,
		},
	}
}

func sampleOpPayment() xdr.Operation {
	return xdr.Operation{
		Body: xdr.OperationBody{
			Type: xdr.OperationTypePayment,
			PaymentOp: &xdr.PaymentOp{
				Destination: ed25519Muxed(0x02),
				Asset:       xdr.Asset{Type: xdr.AssetTypeAssetTypeNative},
				Amount:      100,
			},
		},
	}
}

func sampleOpLPDeposit() xdr.Operation {
	mux := muxedEd25519(0x03, 99)
	return xdr.Operation{
		SourceAccount: &mux,
		Body: xdr.OperationBody{
			Type: xdr.OperationTypeLiquidityPoolDeposit,
			LiquidityPoolDepositOp: &xdr.LiquidityPoolDepositOp{
				LiquidityPoolId: xdr.PoolId(testHash(0x04)),
				MaxAmountA:      10,
				MaxAmountB:      20,
				MinPrice:        xdr.Price{N: 1, D: 2},
				MaxPrice:        xdr.Price{N: 2, D: 1},
			},
		},
	}
}

func sampleEnvV0() xdr.TransactionEnvelope {
	var k xdr.Uint256
	k[0] = 0x01
	return xdr.TransactionEnvelope{
		Type: xdr.EnvelopeTypeEnvelopeTypeTxV0,
		V0: &xdr.TransactionV0Envelope{
			Tx: xdr.TransactionV0{
				SourceAccountEd25519: k,
				Operations:           []xdr.Operation{sampleOpPayment()},
			},
		},
	}
}

func sampleEnvV1(muxed bool) xdr.TransactionEnvelope {
	src := ed25519Muxed(0x05)
	if muxed {
		src = muxedEd25519(0x05, 42)
	}
	return xdr.TransactionEnvelope{
		Type: xdr.EnvelopeTypeEnvelopeTypeTx,
		V1: &xdr.TransactionV1Envelope{
			Tx: xdr.Transaction{
				SourceAccount: src,
				Operations:    []xdr.Operation{sampleOpPayment(), sampleOpLPDeposit()},
			},
		},
	}
}

func sampleEnvFeeBump() xdr.TransactionEnvelope {
	return xdr.TransactionEnvelope{
		Type: xdr.EnvelopeTypeEnvelopeTypeTxFeeBump,
		FeeBump: &xdr.FeeBumpTransactionEnvelope{
			Tx: xdr.FeeBumpTransaction{
				FeeSource: muxedEd25519(0x06, 7),
				InnerTx: xdr.FeeBumpTransactionInnerTx{
					Type: xdr.EnvelopeTypeEnvelopeTypeTx,
					V1: &xdr.TransactionV1Envelope{
						Tx: xdr.Transaction{
							SourceAccount: ed25519Muxed(0x07),
							Operations:    []xdr.Operation{sampleOpPayment()},
						},
					},
				},
			},
		},
	}
}

func opResInnerPayment(code xdr.PaymentResultCode) xdr.OperationResult {
	return xdr.OperationResult{
		Code: xdr.OperationResultCodeOpInner,
		Tr: &xdr.OperationResultTr{
			Type: xdr.OperationTypePayment,
			PaymentResult: &xdr.PaymentResult{
				Code: code,
			},
		},
	}
}

func opResInnerLPDeposit(code xdr.LiquidityPoolDepositResultCode) xdr.OperationResult {
	return xdr.OperationResult{
		Code: xdr.OperationResultCodeOpInner,
		Tr: &xdr.OperationResultTr{
			Type: xdr.OperationTypeLiquidityPoolDeposit,
			LiquidityPoolDepositResult: &xdr.LiquidityPoolDepositResult{
				Code: code,
			},
		},
	}
}

func marshalAndDecode(t *testing.T, lcm xdr.LedgerCloseMeta) *goingest.DecodedLedgerMeta {
	t.Helper()
	var buf bytes.Buffer
	if _, err := xdr.Marshal(&buf, lcm); err != nil {
		t.Fatalf("xdr.Marshal: %v", err)
	}
	decoded, err := goingest.DecodeLedgerCloseMeta(buf.Bytes())
	if err != nil {
		t.Fatalf("DecodeLedgerCloseMeta: %v", err)
	}
	return decoded
}

func TestBuildOperationProjection_V0_V1_V2_AndFeeBumpInvariants(t *testing.T) {
	// Deliberately non-sorted tx hashes to prove application order is preserved.
	hFirst := testHash(0xff)
	hSecond := testHash(0x11)
	hThird := testHash(0xaa)
	hFourth := testHash(0x01)

	v4Ops := []xdr.OperationMetaV2{{}, {}}
	v3Ops := []xdr.OperationMeta{{}}
	v0Ops := []xdr.OperationMeta{}

	// Build LedgerCloseMeta V2 with all 3 envelope types, muxed accounts,
	// fee-bump inner success, fee-bump inner failed (void), outer txBAD_AUTH, and ordinary txSUCCESS.
	lcmV2 := xdr.LedgerCloseMeta{
		V: 2,
		V2: &xdr.LedgerCloseMetaV2{
			LedgerHeader: xdr.LedgerHeaderHistoryEntry{
				Hash: testHash(0xab),
				Header: xdr.LedgerHeader{
					LedgerVersion:      30,
					PreviousLedgerHash: testHash(0xcd),
					LedgerSeq:          12345,
					ScpValue:           xdr.StellarValue{CloseTime: 1700000000},
				},
			},
			TxSet: xdr.GeneralizedTransactionSet{
				V: 1,
				V1TxSet: &xdr.TransactionSetV1{
					Phases: []xdr.TransactionPhase{
						{
							V: 0,
							V0Components: &[]xdr.TxSetComponent{
								{
									Type: xdr.TxSetComponentTypeTxsetCompTxsMaybeDiscountedFee,
									TxsMaybeDiscountedFee: &xdr.TxSetComponentTxsMaybeDiscountedFee{
										Txs: []xdr.TransactionEnvelope{sampleEnvV0(), sampleEnvV1(true)},
									},
								},
							},
						},
						{
							V: 1,
							ParallelTxsComponent: &xdr.ParallelTxsComponent{
								ExecutionStages: []xdr.ParallelTxExecutionStage{
									{
										{sampleEnvFeeBump(), sampleEnvV1(false)},
									},
								},
							},
						},
					},
				},
			},
			TxProcessing: []xdr.TransactionResultMetaV1{
				{
					Result: xdr.TransactionResultPair{
						TransactionHash: hFirst,
						Result: xdr.TransactionResult{
							Result: xdr.TransactionResultResult{
								Code: xdr.TransactionResultCodeTxFeeBumpInnerSuccess,
								InnerResultPair: &xdr.InnerTransactionResultPair{
									TransactionHash: testHash(0x99),
									Result: xdr.InnerTransactionResult{
										Result: xdr.InnerTransactionResultResult{
											Code:    xdr.TransactionResultCodeTxSuccess,
											Results: &[]xdr.OperationResult{opResInnerPayment(xdr.PaymentResultCodePaymentSuccess)},
										},
									},
								},
							},
						},
					},
					TxApplyProcessing: xdr.TransactionMeta{
						V:  4,
						V4: &xdr.TransactionMetaV4{Operations: v4Ops}, // 2 != 1 op result -> independent!
					},
				},
				{
					Result: xdr.TransactionResultPair{
						TransactionHash: hSecond,
						Result: xdr.TransactionResult{
							Result: xdr.TransactionResultResult{
								Code: xdr.TransactionResultCodeTxFeeBumpInnerFailed,
								InnerResultPair: &xdr.InnerTransactionResultPair{
									TransactionHash: testHash(0x88),
									Result: xdr.InnerTransactionResult{
										Result: xdr.InnerTransactionResultResult{
											Code: xdr.TransactionResultCodeTxBadAuth,
										},
									},
								},
							},
						},
					},
					TxApplyProcessing: xdr.TransactionMeta{
						V:          0,
						Operations: &v0Ops,
					},
				},
				{
					Result: xdr.TransactionResultPair{
						TransactionHash: hThird,
						Result: xdr.TransactionResult{
							Result: xdr.TransactionResultResult{
								Code: xdr.TransactionResultCodeTxBadAuth,
							},
						},
					},
					TxApplyProcessing: xdr.TransactionMeta{
						V:  3,
						V3: &xdr.TransactionMetaV3{Operations: v3Ops}, // 1 != 0 op results -> independent!
					},
				},
				{
					Result: xdr.TransactionResultPair{
						TransactionHash: hFourth,
						Result: xdr.TransactionResult{
							Result: xdr.TransactionResultResult{
								Code: xdr.TransactionResultCodeTxSuccess,
								Results: &[]xdr.OperationResult{
									opResInnerPayment(xdr.PaymentResultCodePaymentSuccess),
									{Code: xdr.OperationResultCodeOpBadAuth},
									opResInnerLPDeposit(xdr.LiquidityPoolDepositResultCodeLiquidityPoolDepositSuccess),
								},
							},
						},
					},
					TxApplyProcessing: xdr.TransactionMeta{
						V:  2,
						V2: &xdr.TransactionMetaV2{Operations: []xdr.OperationMeta{{}, {}, {}}},
					},
				},
			},
		},
	}

	decoded := marshalAndDecode(t, lcmV2)
	proj, err := goingest.BuildOperationProjection(decoded)
	if err != nil {
		t.Fatalf("BuildOperationProjection(V2): %v", err)
	}

	// Verify ledger fields
	if proj.ProjectionVersion != "ops-1" || proj.OuterVariant != 2 || proj.Ledger.Sequence != 12345 || proj.Ledger.ProtocolVersion != 30 {
		t.Fatalf("unexpected ledger fields: %+v", proj.Ledger)
	}
	if proj.Ledger.LedgerHash != testHash(0xab).HexString() || proj.Ledger.PreviousLedgerHash != testHash(0xcd).HexString() {
		t.Fatalf("unexpected ledger hashes: %+v", proj.Ledger)
	}

	// Verify tx_set_summary (envelope counts, op counts, muxed count)
	if proj.TxSetSummary.EnvelopeCount != 4 ||
		proj.TxSetSummary.EnvelopeTypeCounts.TxV0 != 1 ||
		proj.TxSetSummary.EnvelopeTypeCounts.Tx != 2 ||
		proj.TxSetSummary.EnvelopeTypeCounts.FeeBump != 1 {
		t.Fatalf("unexpected envelope counts: %+v", proj.TxSetSummary)
	}
	// Muxed sources: sampleEnvV1(true) source + opLPDeposit + sampleEnvV1(false) opLPDeposit + sampleEnvFeeBump feeSource = 4
	if proj.TxSetSummary.MuxedSourceCount != 4 {
		t.Fatalf("expected MuxedSourceCount=4, got %d", proj.TxSetSummary.MuxedSourceCount)
	}
	if proj.TxSetSummary.OpTypeCounts["PAYMENT"] != 4 || proj.TxSetSummary.OpTypeCounts["LIQUIDITY_POOL_DEPOSIT"] != 2 {
		t.Fatalf("unexpected OpTypeCounts: %+v", proj.TxSetSummary.OpTypeCounts)
	}

	// Verify tx_processing order & fee-bump/meta invariants
	if len(proj.TxProcessing) != 4 {
		t.Fatalf("expected 4 tx_processing entries, got %d", len(proj.TxProcessing))
	}
	if proj.TxProcessing[0].TxHash != hFirst.HexString() ||
		proj.TxProcessing[1].TxHash != hSecond.HexString() ||
		proj.TxProcessing[2].TxHash != hThird.HexString() ||
		proj.TxProcessing[3].TxHash != hFourth.HexString() {
		t.Fatal("tx_processing order was not preserved")
	}
	if !proj.TxProcessing[0].HasInnerResult || *proj.TxProcessing[0].InnerTxResultCode != "txSUCCESS" ||
		proj.TxProcessing[0].TxMetaVersion != 4 || proj.TxProcessing[0].OpMetaCount != 2 || len(proj.TxProcessing[0].OpResultCodes) != 1 {
		t.Fatalf("unexpected tx_processing[0]: %+v", proj.TxProcessing[0])
	}
	if !proj.TxProcessing[1].HasInnerResult || *proj.TxProcessing[1].InnerTxResultCode != "txBAD_AUTH" ||
		len(proj.TxProcessing[1].OpResultCodes) != 0 {
		t.Fatalf("unexpected tx_processing[1]: %+v", proj.TxProcessing[1])
	}
	if proj.TxProcessing[2].HasInnerResult || proj.TxProcessing[2].InnerTxResultCode != nil ||
		proj.TxProcessing[2].TxMetaVersion != 3 || proj.TxProcessing[2].OpMetaCount != 1 || len(proj.TxProcessing[2].OpResultCodes) != 0 {
		t.Fatalf("unexpected tx_processing[2]: %+v", proj.TxProcessing[2])
	}
	if proj.TxProcessing[3].OpResultCodes[0] != "opINNER:PAYMENT_RESULT:0" ||
		proj.TxProcessing[3].OpResultCodes[1] != "opBAD_AUTH" ||
		proj.TxProcessing[3].OpResultCodes[2] != "opINNER:LIQUIDITY_POOL_DEPOSIT_RESULT:0" {
		t.Fatalf("unexpected tx_processing[3] op_result_codes: %+v", proj.TxProcessing[3].OpResultCodes)
	}

	// Validate canonical JSON against schemas/operation-semantic-projection.schema.json
	raw, err := adapter.CanonicalOperationProjectionJSON(proj)
	if err != nil {
		t.Fatalf("CanonicalOperationProjectionJSON: %v", err)
	}
	c := jsonschema.NewCompiler()
	doc, _ := jsonschema.UnmarshalJSON(bytes.NewReader(schemas.OperationSemanticProjectionSchemaJSON))
	_ = c.AddResource("ops.schema.json", doc)
	sch, err := c.Compile("ops.schema.json")
	if err != nil {
		t.Fatalf("compile ops schema: %v", err)
	}
	var inst any
	_ = json.Unmarshal(raw, &inst)
	if err := sch.Validate(inst); err != nil {
		t.Fatalf("ops-1 JSON failed schema validation: %v", err)
	}

	// Also verify V0 and V1 outer variants decode cleanly
	lcmV0 := xdr.LedgerCloseMeta{
		V: 0,
		V0: &xdr.LedgerCloseMetaV0{
			LedgerHeader: xdr.LedgerHeaderHistoryEntry{Header: xdr.LedgerHeader{LedgerSeq: 10, LedgerVersion: 12}},
			TxSet:        xdr.TransactionSet{Txs: []xdr.TransactionEnvelope{sampleEnvV0()}},
			TxProcessing: []xdr.TransactionResultMeta{{
				Result: xdr.TransactionResultPair{
					TransactionHash: hFirst,
					Result:          xdr.TransactionResult{Result: xdr.TransactionResultResult{Code: xdr.TransactionResultCodeTxSuccess, Results: &[]xdr.OperationResult{opResInnerPayment(xdr.PaymentResultCodePaymentSuccess)}}},
				},
				TxApplyProcessing: xdr.TransactionMeta{V: 1, V1: &xdr.TransactionMetaV1{Operations: v3Ops}},
			}},
		},
	}
	if p0, err := goingest.BuildOperationProjection(marshalAndDecode(t, lcmV0)); err != nil || p0.OuterVariant != 0 || p0.TxProcessing[0].TxMetaVersion != 1 {
		t.Fatalf("V0 projection failed: err=%v proj=%+v", err, p0)
	}

	lcmV1 := xdr.LedgerCloseMeta{
		V: 1,
		V1: &xdr.LedgerCloseMetaV1{
			LedgerHeader: xdr.LedgerHeaderHistoryEntry{Header: xdr.LedgerHeader{LedgerSeq: 20, LedgerVersion: 20}},
			TxSet: xdr.GeneralizedTransactionSet{
				V: 1,
				V1TxSet: &xdr.TransactionSetV1{
					Phases: []xdr.TransactionPhase{{
						V: 0,
						V0Components: &[]xdr.TxSetComponent{{
							Type: xdr.TxSetComponentTypeTxsetCompTxsMaybeDiscountedFee,
							TxsMaybeDiscountedFee: &xdr.TxSetComponentTxsMaybeDiscountedFee{
								Txs: []xdr.TransactionEnvelope{sampleEnvV1(false)},
							},
						}},
					}},
				},
			},
			TxProcessing: []xdr.TransactionResultMeta{{
				Result: xdr.TransactionResultPair{
					TransactionHash: hSecond,
					Result:          xdr.TransactionResult{Result: xdr.TransactionResultResult{Code: xdr.TransactionResultCodeTxSuccess, Results: &[]xdr.OperationResult{opResInnerPayment(xdr.PaymentResultCodePaymentSuccess)}}},
				},
				TxApplyProcessing: xdr.TransactionMeta{V: 3, V3: &xdr.TransactionMetaV3{Operations: v3Ops}},
			}},
		},
	}
	if p1, err := goingest.BuildOperationProjection(marshalAndDecode(t, lcmV1)); err != nil || p1.OuterVariant != 1 || p1.TxProcessing[0].TxMetaVersion != 3 {
		t.Fatalf("V1 projection failed: err=%v proj=%+v", err, p1)
	}
}

func TestBuildOperationProjection_LimitsAndErrors(t *testing.T) {
	// Exceeding MaxProjectedOperationTxs (32 -> 33) must fail without silent truncation
	txs := make([]xdr.TransactionEnvelope, adapter.MaxProjectedOperationTxs+1)
	procs := make([]xdr.TransactionResultMetaV1, adapter.MaxProjectedOperationTxs+1)
	for i := range txs {
		txs[i] = sampleEnvV1(false)
		procs[i] = xdr.TransactionResultMetaV1{
			Result: xdr.TransactionResultPair{
				TransactionHash: testHash(byte(i + 1)),
				Result:          xdr.TransactionResult{Result: xdr.TransactionResultResult{Code: xdr.TransactionResultCodeTxSuccess, Results: &[]xdr.OperationResult{opResInnerPayment(xdr.PaymentResultCodePaymentSuccess)}}},
			},
			TxApplyProcessing: xdr.TransactionMeta{V: 4, V4: &xdr.TransactionMetaV4{}},
		}
	}
	lcmTooManyTxs := xdr.LedgerCloseMeta{
		V: 2,
		V2: &xdr.LedgerCloseMetaV2{
			LedgerHeader: xdr.LedgerHeaderHistoryEntry{Header: xdr.LedgerHeader{LedgerSeq: 100, LedgerVersion: 30}},
			TxSet: xdr.GeneralizedTransactionSet{
				V: 1,
				V1TxSet: &xdr.TransactionSetV1{
					Phases: []xdr.TransactionPhase{{
						V: 0,
						V0Components: &[]xdr.TxSetComponent{{
							Type:                  xdr.TxSetComponentTypeTxsetCompTxsMaybeDiscountedFee,
							TxsMaybeDiscountedFee: &xdr.TxSetComponentTxsMaybeDiscountedFee{Txs: txs},
						}},
					}},
				},
			},
			TxProcessing: procs,
		},
	}
	if _, err := goingest.BuildOperationProjection(marshalAndDecode(t, lcmTooManyTxs)); !errors.Is(err, goingest.ErrProjectionLimitExceeded) {
		t.Fatalf("expected ErrProjectionLimitExceeded for 33 txs, got %v", err)
	}

	// Exceeding MaxProjectedOperationsTotal (200 -> 201) must fail without silent truncation
	opResults67 := make([]xdr.OperationResult, 67)
	for i := range opResults67 {
		opResults67[i] = opResInnerPayment(xdr.PaymentResultCodePaymentSuccess)
	}
	envs3 := []xdr.TransactionEnvelope{sampleEnvV0(), sampleEnvV0(), sampleEnvV0()}
	procs3 := make([]xdr.TransactionResultMetaV1, 3)
	for i := range procs3 {
		rCopy := append([]xdr.OperationResult(nil), opResults67...)
		procs3[i] = xdr.TransactionResultMetaV1{
			Result: xdr.TransactionResultPair{
				TransactionHash: testHash(byte(i + 1)),
				Result: xdr.TransactionResult{
					Result: xdr.TransactionResultResult{
						Code:    xdr.TransactionResultCodeTxSuccess,
						Results: &rCopy,
					},
				},
			},
			TxApplyProcessing: xdr.TransactionMeta{V: 4, V4: &xdr.TransactionMetaV4{}},
		}
	}
	lcmTooManyOps := xdr.LedgerCloseMeta{
		V: 2,
		V2: &xdr.LedgerCloseMetaV2{
			LedgerHeader: xdr.LedgerHeaderHistoryEntry{Header: xdr.LedgerHeader{LedgerSeq: 101, LedgerVersion: 30}},
			TxSet: xdr.GeneralizedTransactionSet{
				V: 1,
				V1TxSet: &xdr.TransactionSetV1{
					Phases: []xdr.TransactionPhase{{
						V: 0,
						V0Components: &[]xdr.TxSetComponent{{
							Type:                  xdr.TxSetComponentTypeTxsetCompTxsMaybeDiscountedFee,
							TxsMaybeDiscountedFee: &xdr.TxSetComponentTxsMaybeDiscountedFee{Txs: envs3},
						}},
					}},
				},
			},
			TxProcessing: procs3,
		},
	}
	if _, err := goingest.BuildOperationProjection(marshalAndDecode(t, lcmTooManyOps)); !errors.Is(err, goingest.ErrProjectionLimitExceeded) {
		t.Fatalf("expected ErrProjectionLimitExceeded for 201 ops, got %v", err)
	}

	// Unknown enum discriminant in in-memory decoded struct must fail explicitly
	badEnum := marshalAndDecode(t, xdr.LedgerCloseMeta{
		V: 0,
		V0: &xdr.LedgerCloseMetaV0{
			LedgerHeader: xdr.LedgerHeaderHistoryEntry{Header: xdr.LedgerHeader{LedgerSeq: 10, LedgerVersion: 12}},
		},
	})
	badEnum.Meta.V0.TxProcessing = []xdr.TransactionResultMeta{{
		Result: xdr.TransactionResultPair{
			Result: xdr.TransactionResult{Result: xdr.TransactionResultResult{Code: xdr.TransactionResultCode(99)}},
		},
		TxApplyProcessing: xdr.TransactionMeta{V: 4, V4: &xdr.TransactionMetaV4{}},
	}}
	badEnum.Meta.V0.TxSet.Txs = []xdr.TransactionEnvelope{sampleEnvV0()}
	if _, err := goingest.BuildOperationProjection(badEnum); !errors.Is(err, goingest.ErrXDRDecodeFailed) {
		t.Fatalf("expected ErrXDRDecodeFailed for unknown TransactionResultCode, got %v", err)
	}
}
