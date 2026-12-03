package goingest

import (
	"fmt"
	"math"

	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/adapter"
	"github.com/stellar/go-stellar-sdk/xdr"
)

type opProjectionObserver struct {
	onSummaryStart      func()
	onTxProcessingStart func()
}

// BuildOperationProjection constructs a deterministic OperationSemanticProjection
// ("ops-1") from a validated DecodedLedgerMeta without network_passphrase.
func BuildOperationProjection(decoded *DecodedLedgerMeta) (*adapter.OperationSemanticProjection, error) {
	return buildOperationProjectionWithObserver(decoded, nil)
}

func buildOperationProjectionWithObserver(decoded *DecodedLedgerMeta, obs *opProjectionObserver) (proj *adapter.OperationSemanticProjection, err error) {
	if decoded == nil {
		return nil, newError(ErrProjectionFailed, "projection", "nil_decoded_meta",
			"decoded LedgerCloseMeta must not be nil", nil)
	}

	defer func() {
		if r := recover(); r != nil {
			proj = nil
			err = newError(ErrProjectionFailed, "projection", "sdk_panic_recovered",
				fmt.Sprintf("unexpected panic while building ops-1 projection: %v", r), nil)
		}
	}()

	if err := validateLedgerCloseMetaStructure(&decoded.Meta); err != nil {
		return nil, err
	}

	// Count all transaction-set envelopes directly from XDR structures without
	// allocating an intermediate envelope collection. The 32-entry limit applies
	// only to tx_processing, not tx_set_summary.
	envCount, err := countTxSetEnvelopes(&decoded.Meta)
	if err != nil {
		return nil, err
	}

	txSetSummary, err := buildTxSetSummary(&decoded.Meta, envCount, obs)
	if err != nil {
		return nil, err
	}

	txProcessing, err := buildTxProcessingEntries(&decoded.Meta, obs)
	if err != nil {
		return nil, err
	}

	out := &adapter.OperationSemanticProjection{
		ProjectionVersion: adapter.OperationProjectionVersion,
		XDRType:           adapter.InputFormatLedgerCloseMeta,
		OuterVariant:      decoded.OuterVariant,
		Ledger: adapter.LedgerProjection{
			Sequence:           decoded.Meta.LedgerSequence(),
			ProtocolVersion:    decoded.Meta.ProtocolVersion(),
			CloseTimeUnix:      decoded.Meta.LedgerCloseTime(),
			LedgerHash:         decoded.Meta.LedgerHash().HexString(),
			PreviousLedgerHash: decoded.Meta.PreviousLedgerHash().HexString(),
		},
		TxSetSummary: txSetSummary,
		TxProcessing: txProcessing,
	}

	if _, err := adapter.CanonicalOperationProjectionJSON(out); err != nil {
		return nil, newError(ErrProjectionLimitExceeded, "projection", "projection_limit_exceeded",
			fmt.Sprintf("ops-1 projection exceeds contract/budget limits: %v", err), err)
	}

	return out, nil
}

func addUint32Count(cur uint32, n int) (uint32, error) {
	if n < 0 || uint64(n) > math.MaxUint32-uint64(cur) {
		return 0, newError(ErrXDRDecodeFailed, "decode", "tx_count_overflow",
			"transaction-set envelope count exceeds uint32 range", nil)
	}
	return cur + uint32(n), nil
}

func countTxSetEnvelopes(lcm *xdr.LedgerCloseMeta) (uint32, error) {
	switch lcm.V {
	case 0:
		return addUint32Count(0, len(lcm.MustV0().TxSet.Txs))
	case 1:
		return countGeneralizedEnvelopes(lcm.MustV1().TxSet)
	case 2:
		return countGeneralizedEnvelopes(lcm.MustV2().TxSet)
	default:
		return 0, newError(ErrUnsupportedXDRVariant, "decode", "unsupported_lcm_variant",
			fmt.Sprintf("unsupported LedgerCloseMeta outer variant V=%d", lcm.V), nil)
	}
}

func countGeneralizedEnvelopes(ts xdr.GeneralizedTransactionSet) (uint32, error) {
	if ts.V != 1 || ts.V1TxSet == nil {
		return 0, nil
	}
	var count uint32
	for _, ph := range ts.V1TxSet.Phases {
		switch ph.V {
		case 0:
			if ph.V0Components != nil {
				for _, c := range *ph.V0Components {
					if c.TxsMaybeDiscountedFee != nil {
						var err error
						count, err = addUint32Count(count, len(c.TxsMaybeDiscountedFee.Txs))
						if err != nil {
							return 0, err
						}
					}
				}
			}
		case 1:
			if ph.ParallelTxsComponent != nil {
				for _, stage := range ph.ParallelTxsComponent.ExecutionStages {
					for _, cluster := range stage {
						var err error
						count, err = addUint32Count(count, len(cluster))
						if err != nil {
							return 0, err
						}
					}
				}
			}
		}
	}
	return count, nil
}

func buildTxSetSummary(lcm *xdr.LedgerCloseMeta, envelopeCount uint32, obs *opProjectionObserver) (adapter.TxSetSummaryProjection, error) {
	if obs != nil && obs.onSummaryStart != nil {
		obs.onSummaryStart()
	}

	summary := adapter.TxSetSummaryProjection{
		EnvelopeCount: envelopeCount,
		OpTypeCounts:  map[string]uint32{},
	}

	err := forEachTxSetEnvelope(lcm, func(env *xdr.TransactionEnvelope) error {
		switch env.Type {
		case xdr.EnvelopeTypeEnvelopeTypeTxV0:
			if env.V0 == nil {
				return newError(ErrXDRDecodeFailed, "decode", "nil_tx_v0_envelope",
					"EnvelopeTypeTxV0 has nil V0 payload", nil)
			}
			summary.EnvelopeTypeCounts.TxV0++
			return accumulateOps(&summary, env.V0.Tx.Operations)
		case xdr.EnvelopeTypeEnvelopeTypeTx:
			if env.V1 == nil {
				return newError(ErrXDRDecodeFailed, "decode", "nil_tx_v1_envelope",
					"EnvelopeTypeTx has nil V1 payload", nil)
			}
			summary.EnvelopeTypeCounts.Tx++
			if env.V1.Tx.SourceAccount.Type == xdr.CryptoKeyTypeKeyTypeMuxedEd25519 {
				summary.MuxedSourceCount++
			}
			return accumulateOps(&summary, env.V1.Tx.Operations)
		case xdr.EnvelopeTypeEnvelopeTypeTxFeeBump:
			if env.FeeBump == nil {
				return newError(ErrXDRDecodeFailed, "decode", "nil_fee_bump_envelope",
					"EnvelopeTypeTxFeeBump has nil FeeBump payload", nil)
			}
			summary.EnvelopeTypeCounts.FeeBump++
			if env.FeeBump.Tx.FeeSource.Type == xdr.CryptoKeyTypeKeyTypeMuxedEd25519 {
				summary.MuxedSourceCount++
			}
			inner := env.FeeBump.Tx.InnerTx
			if inner.Type != xdr.EnvelopeTypeEnvelopeTypeTx || inner.V1 == nil {
				return newError(ErrXDRDecodeFailed, "decode", "invalid_fee_bump_inner_tx",
					fmt.Sprintf("fee-bump inner tx has invalid type %d or nil V1 payload", inner.Type), nil)
			}
			if inner.V1.Tx.SourceAccount.Type == xdr.CryptoKeyTypeKeyTypeMuxedEd25519 {
				summary.MuxedSourceCount++
			}
			return accumulateOps(&summary, inner.V1.Tx.Operations)
		default:
			return newError(ErrXDRDecodeFailed, "decode", "unknown_envelope_type",
				fmt.Sprintf("unknown TransactionEnvelope type %d", env.Type), nil)
		}
	})
	if err != nil {
		return adapter.TxSetSummaryProjection{}, err
	}

	return summary, nil
}

func forEachTxSetEnvelope(lcm *xdr.LedgerCloseMeta, fn func(*xdr.TransactionEnvelope) error) error {
	switch lcm.V {
	case 0:
		txs := lcm.MustV0().TxSet.Txs
		for i := range txs {
			if err := fn(&txs[i]); err != nil {
				return err
			}
		}
		return nil
	case 1:
		return forEachGeneralizedEnvelope(lcm.MustV1().TxSet, fn)
	case 2:
		return forEachGeneralizedEnvelope(lcm.MustV2().TxSet, fn)
	default:
		return newError(ErrUnsupportedXDRVariant, "decode", "unsupported_lcm_variant",
			fmt.Sprintf("unsupported LedgerCloseMeta outer variant V=%d", lcm.V), nil)
	}
}

func forEachGeneralizedEnvelope(ts xdr.GeneralizedTransactionSet, fn func(*xdr.TransactionEnvelope) error) error {
	if ts.V != 1 || ts.V1TxSet == nil {
		return nil
	}
	for _, ph := range ts.V1TxSet.Phases {
		switch ph.V {
		case 0:
			if ph.V0Components != nil {
				components := *ph.V0Components
				for i := range components {
					if components[i].TxsMaybeDiscountedFee != nil {
						txs := components[i].TxsMaybeDiscountedFee.Txs
						for j := range txs {
							if err := fn(&txs[j]); err != nil {
								return err
							}
						}
					}
				}
			}
		case 1:
			if ph.ParallelTxsComponent != nil {
				stages := ph.ParallelTxsComponent.ExecutionStages
				for i := range stages {
					for j := range stages[i] {
						cluster := stages[i][j]
						for k := range cluster {
							if err := fn(&cluster[k]); err != nil {
								return err
							}
						}
					}
				}
			}
		}
	}
	return nil
}

func accumulateOps(summary *adapter.TxSetSummaryProjection, ops []xdr.Operation) error {
	for _, op := range ops {
		if op.SourceAccount != nil && op.SourceAccount.Type == xdr.CryptoKeyTypeKeyTypeMuxedEd25519 {
			summary.MuxedSourceCount++
		}
		name, err := adapter.MapOperationType(op.Body.Type)
		if err != nil {
			return newError(ErrXDRDecodeFailed, "decode", "unknown_operation_type",
				err.Error(), err)
		}
		summary.OpTypeCounts[name]++
	}
	return nil
}

func txProcessingLen(lcm *xdr.LedgerCloseMeta) (int, error) {
	switch lcm.V {
	case 0:
		return len(lcm.MustV0().TxProcessing), nil
	case 1:
		return len(lcm.MustV1().TxProcessing), nil
	case 2:
		return len(lcm.MustV2().TxProcessing), nil
	default:
		return 0, newError(ErrUnsupportedXDRVariant, "decode", "unsupported_lcm_variant",
			fmt.Sprintf("unsupported LedgerCloseMeta outer variant V=%d", lcm.V), nil)
	}
}

func buildTxProcessingEntries(lcm *xdr.LedgerCloseMeta, obs *opProjectionObserver) ([]adapter.OperationTxProcessingEntry, error) {
	procLen, err := txProcessingLen(lcm)
	if err != nil {
		return nil, err
	}
	if procLen > adapter.MaxProjectedOperationTxs {
		return nil, newError(ErrProjectionLimitExceeded, "projection", "projection_limit_exceeded",
			fmt.Sprintf("tx_processing length %d exceeds MaxProjectedOperationTxs (%d)",
				procLen, adapter.MaxProjectedOperationTxs), nil)
	}

	if obs != nil && obs.onTxProcessingStart != nil {
		obs.onTxProcessingStart()
	}

	entries := make([]adapter.OperationTxProcessingEntry, 0, procLen)
	totalOps := 0
	appendItem := func(idx int, result xdr.TransactionResultPair, meta xdr.TransactionMeta) error {
		entry, err := projectTxProcessingItem(idx, result, meta)
		if err != nil {
			return err
		}
		totalOps += len(entry.OpResultCodes)
		if totalOps > adapter.MaxProjectedOperationsTotal {
			return newError(ErrProjectionLimitExceeded, "projection", "projection_limit_exceeded",
				fmt.Sprintf("total op_result_codes count %d exceeds MaxProjectedOperationsTotal (%d)",
					totalOps, adapter.MaxProjectedOperationsTotal), nil)
		}
		entries = append(entries, entry)
		return nil
	}

	switch lcm.V {
	case 0:
		procs := lcm.MustV0().TxProcessing
		for i := range procs {
			if err := appendItem(i, procs[i].Result, procs[i].TxApplyProcessing); err != nil {
				return nil, err
			}
		}
	case 1:
		procs := lcm.MustV1().TxProcessing
		for i := range procs {
			if err := appendItem(i, procs[i].Result, procs[i].TxApplyProcessing); err != nil {
				return nil, err
			}
		}
	case 2:
		procs := lcm.MustV2().TxProcessing
		for i := range procs {
			if err := appendItem(i, procs[i].Result, procs[i].TxApplyProcessing); err != nil {
				return nil, err
			}
		}
	}
	return entries, nil
}

func projectTxProcessingItem(idx int, resPair xdr.TransactionResultPair, meta xdr.TransactionMeta) (adapter.OperationTxProcessingEntry, error) {
	outerCode := resPair.Result.Result.Code
	outerCodeStr, err := adapter.MapTransactionResultCode(outerCode)
	if err != nil {
		return adapter.OperationTxProcessingEntry{}, newError(ErrXDRDecodeFailed, "decode", "unknown_tx_result_code",
			fmt.Sprintf("tx_processing[%d]: %v", idx, err), err)
	}

	var (
		hasInner     bool
		innerCodePtr *string
		opResults    []xdr.OperationResult
	)

	switch outerCode {
	case xdr.TransactionResultCodeTxFeeBumpInnerSuccess, xdr.TransactionResultCodeTxFeeBumpInnerFailed:
		if resPair.Result.Result.InnerResultPair == nil {
			return adapter.OperationTxProcessingEntry{}, newError(ErrXDRDecodeFailed, "decode", "nil_inner_result_pair",
				fmt.Sprintf("tx_processing[%d]: %s has nil InnerResultPair", idx, outerCodeStr), nil)
		}
		hasInner = true
		innerRes := resPair.Result.Result.InnerResultPair.Result.Result
		innerCodeStr, err := adapter.MapTransactionResultCode(innerRes.Code)
		if err != nil {
			return adapter.OperationTxProcessingEntry{}, newError(ErrXDRDecodeFailed, "decode", "unknown_inner_tx_result_code",
				fmt.Sprintf("tx_processing[%d]: %v", idx, err), err)
		}
		innerCodePtr = &innerCodeStr
		if innerRes.Results != nil {
			opResults = *innerRes.Results
		}
	case xdr.TransactionResultCodeTxSuccess, xdr.TransactionResultCodeTxFailed:
		if resPair.Result.Result.Results != nil {
			opResults = *resPair.Result.Result.Results
		}
	}

	opResultCodes := make([]string, 0, len(opResults))
	for j, opRes := range opResults {
		formatted, err := formatGoOperationResult(opRes)
		if err != nil {
			return adapter.OperationTxProcessingEntry{}, newError(ErrXDRDecodeFailed, "decode", "unknown_op_result",
				fmt.Sprintf("tx_processing[%d].op_result[%d]: %v", idx, j, err), err)
		}
		opResultCodes = append(opResultCodes, formatted)
	}

	opMetaCount, err := countTxMetaOps(meta)
	if err != nil {
		return adapter.OperationTxProcessingEntry{}, newError(ErrXDRDecodeFailed, "decode", "invalid_tx_meta",
			fmt.Sprintf("tx_processing[%d]: %v", idx, err), err)
	}

	return adapter.OperationTxProcessingEntry{
		TxHash:            resPair.TransactionHash.HexString(),
		TxResultCode:      outerCodeStr,
		HasInnerResult:    hasInner,
		InnerTxResultCode: innerCodePtr,
		TxMetaVersion:     meta.V,
		OpMetaCount:       opMetaCount,
		OpResultCodes:     opResultCodes,
	}, nil
}

func countTxMetaOps(meta xdr.TransactionMeta) (uint32, error) {
	switch meta.V {
	case 0:
		if meta.Operations == nil {
			return 0, fmt.Errorf("TransactionMeta V0 has nil Operations")
		}
		return uint32(len(*meta.Operations)), nil
	case 1:
		if meta.V1 == nil {
			return 0, fmt.Errorf("TransactionMeta V1 has nil V1 payload")
		}
		return uint32(len(meta.V1.Operations)), nil
	case 2:
		if meta.V2 == nil {
			return 0, fmt.Errorf("TransactionMeta V2 has nil V2 payload")
		}
		return uint32(len(meta.V2.Operations)), nil
	case 3:
		if meta.V3 == nil {
			return 0, fmt.Errorf("TransactionMeta V3 has nil V3 payload")
		}
		return uint32(len(meta.V3.Operations)), nil
	case 4:
		if meta.V4 == nil {
			return 0, fmt.Errorf("TransactionMeta V4 has nil V4 payload")
		}
		return uint32(len(meta.V4.Operations)), nil
	default:
		return 0, fmt.Errorf("unsupported TransactionMeta.V=%d", meta.V)
	}
}

func formatGoOperationResult(opRes xdr.OperationResult) (string, error) {
	if opRes.Code != xdr.OperationResultCodeOpInner {
		return adapter.FormatOperationResultEntry(opRes.Code, 0, 0)
	}
	if opRes.Tr == nil {
		return "", fmt.Errorf("opINNER result has nil Tr payload")
	}
	innerCode, err := extractOpResultTrInnerCode(opRes.Tr)
	if err != nil {
		return "", err
	}
	return adapter.FormatOperationResultEntry(opRes.Code, opRes.Tr.Type, innerCode)
}

func extractOpResultTrInnerCode(tr *xdr.OperationResultTr) (int32, error) {
	switch tr.Type {
	case xdr.OperationTypeCreateAccount:
		if tr.CreateAccountResult == nil {
			return 0, fmt.Errorf("nil CreateAccountResult")
		}
		return int32(tr.CreateAccountResult.Code), nil
	case xdr.OperationTypePayment:
		if tr.PaymentResult == nil {
			return 0, fmt.Errorf("nil PaymentResult")
		}
		return int32(tr.PaymentResult.Code), nil
	case xdr.OperationTypePathPaymentStrictReceive:
		if tr.PathPaymentStrictReceiveResult == nil {
			return 0, fmt.Errorf("nil PathPaymentStrictReceiveResult")
		}
		return int32(tr.PathPaymentStrictReceiveResult.Code), nil
	case xdr.OperationTypeManageSellOffer:
		if tr.ManageSellOfferResult == nil {
			return 0, fmt.Errorf("nil ManageSellOfferResult")
		}
		return int32(tr.ManageSellOfferResult.Code), nil
	case xdr.OperationTypeCreatePassiveSellOffer:
		if tr.CreatePassiveSellOfferResult == nil {
			return 0, fmt.Errorf("nil CreatePassiveSellOfferResult")
		}
		return int32(tr.CreatePassiveSellOfferResult.Code), nil
	case xdr.OperationTypeSetOptions:
		if tr.SetOptionsResult == nil {
			return 0, fmt.Errorf("nil SetOptionsResult")
		}
		return int32(tr.SetOptionsResult.Code), nil
	case xdr.OperationTypeChangeTrust:
		if tr.ChangeTrustResult == nil {
			return 0, fmt.Errorf("nil ChangeTrustResult")
		}
		return int32(tr.ChangeTrustResult.Code), nil
	case xdr.OperationTypeAllowTrust:
		if tr.AllowTrustResult == nil {
			return 0, fmt.Errorf("nil AllowTrustResult")
		}
		return int32(tr.AllowTrustResult.Code), nil
	case xdr.OperationTypeAccountMerge:
		if tr.AccountMergeResult == nil {
			return 0, fmt.Errorf("nil AccountMergeResult")
		}
		return int32(tr.AccountMergeResult.Code), nil
	case xdr.OperationTypeInflation:
		if tr.InflationResult == nil {
			return 0, fmt.Errorf("nil InflationResult")
		}
		return int32(tr.InflationResult.Code), nil
	case xdr.OperationTypeManageData:
		if tr.ManageDataResult == nil {
			return 0, fmt.Errorf("nil ManageDataResult")
		}
		return int32(tr.ManageDataResult.Code), nil
	case xdr.OperationTypeBumpSequence:
		if tr.BumpSeqResult == nil {
			return 0, fmt.Errorf("nil BumpSeqResult")
		}
		return int32(tr.BumpSeqResult.Code), nil
	case xdr.OperationTypeManageBuyOffer:
		if tr.ManageBuyOfferResult == nil {
			return 0, fmt.Errorf("nil ManageBuyOfferResult")
		}
		return int32(tr.ManageBuyOfferResult.Code), nil
	case xdr.OperationTypePathPaymentStrictSend:
		if tr.PathPaymentStrictSendResult == nil {
			return 0, fmt.Errorf("nil PathPaymentStrictSendResult")
		}
		return int32(tr.PathPaymentStrictSendResult.Code), nil
	case xdr.OperationTypeCreateClaimableBalance:
		if tr.CreateClaimableBalanceResult == nil {
			return 0, fmt.Errorf("nil CreateClaimableBalanceResult")
		}
		return int32(tr.CreateClaimableBalanceResult.Code), nil
	case xdr.OperationTypeClaimClaimableBalance:
		if tr.ClaimClaimableBalanceResult == nil {
			return 0, fmt.Errorf("nil ClaimClaimableBalanceResult")
		}
		return int32(tr.ClaimClaimableBalanceResult.Code), nil
	case xdr.OperationTypeBeginSponsoringFutureReserves:
		if tr.BeginSponsoringFutureReservesResult == nil {
			return 0, fmt.Errorf("nil BeginSponsoringFutureReservesResult")
		}
		return int32(tr.BeginSponsoringFutureReservesResult.Code), nil
	case xdr.OperationTypeEndSponsoringFutureReserves:
		if tr.EndSponsoringFutureReservesResult == nil {
			return 0, fmt.Errorf("nil EndSponsoringFutureReservesResult")
		}
		return int32(tr.EndSponsoringFutureReservesResult.Code), nil
	case xdr.OperationTypeRevokeSponsorship:
		if tr.RevokeSponsorshipResult == nil {
			return 0, fmt.Errorf("nil RevokeSponsorshipResult")
		}
		return int32(tr.RevokeSponsorshipResult.Code), nil
	case xdr.OperationTypeClawback:
		if tr.ClawbackResult == nil {
			return 0, fmt.Errorf("nil ClawbackResult")
		}
		return int32(tr.ClawbackResult.Code), nil
	case xdr.OperationTypeClawbackClaimableBalance:
		if tr.ClawbackClaimableBalanceResult == nil {
			return 0, fmt.Errorf("nil ClawbackClaimableBalanceResult")
		}
		return int32(tr.ClawbackClaimableBalanceResult.Code), nil
	case xdr.OperationTypeSetTrustLineFlags:
		if tr.SetTrustLineFlagsResult == nil {
			return 0, fmt.Errorf("nil SetTrustLineFlagsResult")
		}
		return int32(tr.SetTrustLineFlagsResult.Code), nil
	case xdr.OperationTypeLiquidityPoolDeposit:
		if tr.LiquidityPoolDepositResult == nil {
			return 0, fmt.Errorf("nil LiquidityPoolDepositResult")
		}
		return int32(tr.LiquidityPoolDepositResult.Code), nil
	case xdr.OperationTypeLiquidityPoolWithdraw:
		if tr.LiquidityPoolWithdrawResult == nil {
			return 0, fmt.Errorf("nil LiquidityPoolWithdrawResult")
		}
		return int32(tr.LiquidityPoolWithdrawResult.Code), nil
	case xdr.OperationTypeInvokeHostFunction:
		if tr.InvokeHostFunctionResult == nil {
			return 0, fmt.Errorf("nil InvokeHostFunctionResult")
		}
		return int32(tr.InvokeHostFunctionResult.Code), nil
	case xdr.OperationTypeExtendFootprintTtl:
		if tr.ExtendFootprintTtlResult == nil {
			return 0, fmt.Errorf("nil ExtendFootprintTtlResult")
		}
		return int32(tr.ExtendFootprintTtlResult.Code), nil
	case xdr.OperationTypeRestoreFootprint:
		if tr.RestoreFootprintResult == nil {
			return 0, fmt.Errorf("nil RestoreFootprintResult")
		}
		return int32(tr.RestoreFootprintResult.Code), nil
	default:
		return 0, fmt.Errorf("unknown OperationResultTr type %d", tr.Type)
	}
}
