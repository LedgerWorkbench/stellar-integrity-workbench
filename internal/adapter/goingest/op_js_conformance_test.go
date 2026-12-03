package goingest_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stellar/go-stellar-sdk/xdr"

	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/adapter"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/adapter/goingest"
)

func TestGoAndJSXDROperationProjectionConformance(t *testing.T) {
	nodeBin, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node binary not installed in PATH")
	}
	scriptPath, err := filepath.Abs(filepath.Join("..", "..", "..", "adapters", "js-xdr-adapter", "src", "index.js"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(scriptPath); err != nil {
		t.Skipf("js-xdr-adapter not present at %s: %v", scriptPath, err)
	}

	opPaySuccess := xdr.OperationResult{
		Code: xdr.OperationResultCodeOpInner,
		Tr: &xdr.OperationResultTr{
			Type: xdr.OperationTypePayment,
			PaymentResult: &xdr.PaymentResult{
				Code: xdr.PaymentResultCodePaymentSuccess,
			},
		},
	}
	opLPUnderfunded := xdr.OperationResult{
		Code: xdr.OperationResultCodeOpInner,
		Tr: &xdr.OperationResultTr{
			Type: xdr.OperationTypeLiquidityPoolDeposit,
			LiquidityPoolDepositResult: &xdr.LiquidityPoolDepositResult{
				Code: xdr.LiquidityPoolDepositResultCodeLiquidityPoolDepositUnderfunded,
			},
		},
	}
	opBadAuth := xdr.OperationResult{
		Code: xdr.OperationResultCodeOpBadAuth,
	}

	makeMeta := func(v int32, opCount int) xdr.TransactionMeta {
		ops := make([]xdr.OperationMeta, opCount)
		switch v {
		case 0:
			return xdr.TransactionMeta{V: 0, Operations: &ops}
		case 1:
			return xdr.TransactionMeta{V: 1, V1: &xdr.TransactionMetaV1{Operations: ops}}
		case 2:
			return xdr.TransactionMeta{V: 2, V2: &xdr.TransactionMetaV2{Operations: ops}}
		case 3:
			return xdr.TransactionMeta{V: 3, V3: &xdr.TransactionMetaV3{Operations: ops}}
		case 4:
			return xdr.TransactionMeta{V: 4, V4: &xdr.TransactionMetaV4{}}
		default:
			t.Fatalf("unexpected meta version %d", v)
			return xdr.TransactionMeta{}
		}
	}

	makeHeader := func(seq uint32, proto uint32) xdr.LedgerHeaderHistoryEntry {
		return xdr.LedgerHeaderHistoryEntry{
			Hash: testHash(byte(seq & 0xff)),
			Header: xdr.LedgerHeader{
				LedgerVersion:      xdr.Uint32(proto),
				PreviousLedgerHash: testHash(0x22),
				ScpValue: xdr.StellarValue{
					CloseTime: 1700000000,
					Ext:       xdr.StellarValueExt{V: xdr.StellarValueTypeStellarValueBasic},
				},
				LedgerSeq: xdr.Uint32(seq),
			},
		}
	}

	makeResPair := func(hashByte byte, res xdr.TransactionResultResult) xdr.TransactionResultPair {
		return xdr.TransactionResultPair{
			TransactionHash: testHash(hashByte),
			Result: xdr.TransactionResult{
				FeeCharged: 100,
				Result:     res,
			},
		}
	}

	innerFailPair := &xdr.InnerTransactionResultPair{
		TransactionHash: testHash(0x99),
		Result: xdr.InnerTransactionResult{
			FeeCharged: 50,
			Result: xdr.InnerTransactionResultResult{
				Code:    xdr.TransactionResultCodeTxFailed,
				Results: &[]xdr.OperationResult{opBadAuth},
			},
		},
	}

	fixtures := []struct {
		name string
		lcm  xdr.LedgerCloseMeta
	}{
		{
			name: "v0_mixed_envelopes_and_meta_v0_v1",
			lcm: xdr.LedgerCloseMeta{
				V: 0,
				V0: &xdr.LedgerCloseMetaV0{
					LedgerHeader: makeHeader(100, 19),
					TxSet: xdr.TransactionSet{
						PreviousLedgerHash: testHash(0x22),
						Txs: []xdr.TransactionEnvelope{
							sampleEnvV0(),
							sampleEnvV1(true),
							sampleEnvFeeBump(),
						},
					},
					TxProcessing: []xdr.TransactionResultMeta{
						{
							Result: makeResPair(0x01, xdr.TransactionResultResult{
								Code:    xdr.TransactionResultCodeTxSuccess,
								Results: &[]xdr.OperationResult{opPaySuccess},
							}),
							TxApplyProcessing: makeMeta(0, 1),
						},
						{
							Result: makeResPair(0x02, xdr.TransactionResultResult{
								Code:    xdr.TransactionResultCodeTxFailed,
								Results: &[]xdr.OperationResult{opPaySuccess, opLPUnderfunded},
							}),
							TxApplyProcessing: makeMeta(1, 2),
						},
						{
							Result: makeResPair(0x03, xdr.TransactionResultResult{
								Code:            xdr.TransactionResultCodeTxFeeBumpInnerFailed,
								InnerResultPair: innerFailPair,
							}),
							TxApplyProcessing: makeMeta(2, 0),
						},
					},
				},
			},
		},
		{
			name: "v1_generalized_v0_components_meta_v3",
			lcm: xdr.LedgerCloseMeta{
				V: 1,
				V1: &xdr.LedgerCloseMetaV1{
					LedgerHeader: makeHeader(200, 20),
					TxSet: xdr.GeneralizedTransactionSet{
						V: 1,
						V1TxSet: &xdr.TransactionSetV1{
							PreviousLedgerHash: testHash(0x22),
							Phases: []xdr.TransactionPhase{
								{
									V: 0,
									V0Components: &[]xdr.TxSetComponent{
										{
											Type: xdr.TxSetComponentTypeTxsetCompTxsMaybeDiscountedFee,
											TxsMaybeDiscountedFee: &xdr.TxSetComponentTxsMaybeDiscountedFee{
												Txs: []xdr.TransactionEnvelope{sampleEnvV1(false)},
											},
										},
									},
								},
							},
						},
					},
					TxProcessing: []xdr.TransactionResultMeta{
						{
							Result: makeResPair(0x11, xdr.TransactionResultResult{
								Code:    xdr.TransactionResultCodeTxSuccess,
								Results: &[]xdr.OperationResult{opPaySuccess, opLPUnderfunded},
							}),
							TxApplyProcessing: makeMeta(3, 2),
						},
					},
				},
			},
		},
		{
			name: "v2_parallel_txs_component_meta_v4",
			lcm: xdr.LedgerCloseMeta{
				V: 2,
				V2: &xdr.LedgerCloseMetaV2{
					LedgerHeader: makeHeader(250, 22),
					TxSet: xdr.GeneralizedTransactionSet{
						V: 1,
						V1TxSet: &xdr.TransactionSetV1{
							PreviousLedgerHash: testHash(0x22),
							Phases: []xdr.TransactionPhase{
								{
									V: 1,
									ParallelTxsComponent: &xdr.ParallelTxsComponent{
										ExecutionStages: []xdr.ParallelTxExecutionStage{
											{
												xdr.DependentTxCluster{sampleEnvV1(true)},
											},
										},
									},
								},
							},
						},
					},
					TxProcessing: []xdr.TransactionResultMetaV1{
						{
							Result: makeResPair(0x21, xdr.TransactionResultResult{
								Code: xdr.TransactionResultCodeTxBadSeq,
							}),
							TxApplyProcessing: makeMeta(4, 0),
						},
					},
				},
			},
		},
	}

	tmpDir := t.TempDir()
	for _, tc := range fixtures {
		t.Run(tc.name, func(t *testing.T) {
			rawXDR, err := tc.lcm.MarshalBinary()
			if err != nil {
				t.Fatalf("MarshalBinary: %v", err)
			}
			xdrPath := filepath.Join(tmpDir, tc.name+".xdr")
			if err := os.WriteFile(xdrPath, rawXDR, 0o600); err != nil {
				t.Fatal(err)
			}
			sum := sha256.Sum256(rawXDR)
			shaHex := hex.EncodeToString(sum[:])

			decoded := &goingest.DecodedLedgerMeta{
				Meta:         tc.lcm,
				OuterVariant: tc.lcm.V,
			}
			goProj, err := goingest.BuildOperationProjection(decoded)
			if err != nil {
				t.Fatalf("go BuildOperationProjection: %v", err)
			}
			goJSON, err := adapter.CanonicalOperationProjectionJSON(goProj)
			if err != nil {
				t.Fatalf("go CanonicalOperationProjectionJSON: %v", err)
			}

			reqBody, err := json.Marshal(map[string]any{
				"schema_version": "1",
				"run_id":         "conformance-run",
				"case_id":        tc.name,
				"operation":      adapter.OperationDecodeLedgerOperations,
				"input_path":     xdrPath,
				"input_format":   adapter.InputFormatLedgerCloseMeta,
				"input_sha256":   shaHex,
				"target": map[string]string{
					"adapter_id":      adapter.AdapterIDJSXDR,
					"adapter_version": adapter.DefaultJSAdapterVersion,
					"sdk_version":     adapter.PinnedJSSDKVersion,
				},
				"limits": map[string]int{
					"timeout_ms":       30000,
					"max_input_bytes":  1048576,
					"max_output_bytes": 1048576,
				},
			})
			if err != nil {
				t.Fatal(err)
			}

			cmd := exec.Command(nodeBin, scriptPath)
			cmd.Stdin = bytes.NewReader(reqBody)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			if err := cmd.Run(); err != nil {
				t.Fatalf("node js-xdr-adapter failed: %v\nstderr: %s\nstdout: %s", err, stderr.String(), stdout.String())
			}

			var jsResp struct {
				SemanticProjection adapter.OperationSemanticProjection `json:"semantic_projection"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &jsResp); err != nil {
				t.Fatalf("unmarshal js response: %v\nstdout: %s", err, stdout.String())
			}
			jsJSON, err := adapter.CanonicalOperationProjectionJSON(&jsResp.SemanticProjection)
			if err != nil {
				t.Fatalf("js CanonicalOperationProjectionJSON: %v", err)
			}

			if !bytes.Equal(goJSON, jsJSON) {
				t.Fatalf("Go vs JS ops-1 canonical JSON mismatch:\nGo: %s\nJS: %s", string(goJSON), string(jsJSON))
			}
		})
	}
}
