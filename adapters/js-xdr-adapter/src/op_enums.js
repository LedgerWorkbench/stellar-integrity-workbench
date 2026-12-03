import { xdr } from "@stellar/stellar-sdk";
import { AdapterError, EXIT_DECODE_ERROR } from "./protocol.js";

/**
 * Exhaustive canonical mappings for Stellar XDR operation-level enums
 * matching ops-1 (OperationSemanticProjection) and @stellar/stellar-sdk@17.4.0.
 */

export const CANONICAL_OPERATION_TYPES = Object.freeze({
  createAccount: "CREATE_ACCOUNT",
  payment: "PAYMENT",
  pathPaymentStrictReceive: "PATH_PAYMENT_STRICT_RECEIVE",
  manageSellOffer: "MANAGE_SELL_OFFER",
  createPassiveSellOffer: "CREATE_PASSIVE_SELL_OFFER",
  setOptions: "SET_OPTIONS",
  changeTrust: "CHANGE_TRUST",
  allowTrust: "ALLOW_TRUST",
  accountMerge: "ACCOUNT_MERGE",
  inflation: "INFLATION",
  manageData: "MANAGE_DATA",
  bumpSequence: "BUMP_SEQUENCE",
  manageBuyOffer: "MANAGE_BUY_OFFER",
  pathPaymentStrictSend: "PATH_PAYMENT_STRICT_SEND",
  createClaimableBalance: "CREATE_CLAIMABLE_BALANCE",
  claimClaimableBalance: "CLAIM_CLAIMABLE_BALANCE",
  beginSponsoringFutureReserves: "BEGIN_SPONSORING_FUTURE_RESERVES",
  endSponsoringFutureReserves: "END_SPONSORING_FUTURE_RESERVES",
  revokeSponsorship: "REVOKE_SPONSORSHIP",
  clawback: "CLAWBACK",
  clawbackClaimableBalance: "CLAWBACK_CLAIMABLE_BALANCE",
  setTrustLineFlags: "SET_TRUST_LINE_FLAGS",
  liquidityPoolDeposit: "LIQUIDITY_POOL_DEPOSIT",
  liquidityPoolWithdraw: "LIQUIDITY_POOL_WITHDRAW",
  invokeHostFunction: "INVOKE_HOST_FUNCTION",
  extendFootprintTtl: "EXTEND_FOOTPRINT_TTL",
  restoreFootprint: "RESTORE_FOOTPRINT",
});

export const CANONICAL_OPERATION_RESULT_CODES = Object.freeze({
  opInner: "opINNER",
  opBadAuth: "opBAD_AUTH",
  opNoAccount: "opNO_ACCOUNT",
  opNotSupported: "opNOT_SUPPORTED",
  opTooManySubentries: "opTOO_MANY_SUBENTRIES",
  opExceededWorkLimit: "opEXCEEDED_WORK_LIMIT",
  opTooManySponsoring: "opTOO_MANY_SPONSORING",
});

export const CANONICAL_OPERATION_RESULT_TR_TYPES = Object.freeze({
  createAccount: "CREATE_ACCOUNT_RESULT",
  payment: "PAYMENT_RESULT",
  pathPaymentStrictReceive: "PATH_PAYMENT_STRICT_RECEIVE_RESULT",
  manageSellOffer: "MANAGE_SELL_OFFER_RESULT",
  createPassiveSellOffer: "CREATE_PASSIVE_SELL_OFFER_RESULT",
  setOptions: "SET_OPTIONS_RESULT",
  changeTrust: "CHANGE_TRUST_RESULT",
  allowTrust: "ALLOW_TRUST_RESULT",
  accountMerge: "ACCOUNT_MERGE_RESULT",
  inflation: "INFLATION_RESULT",
  manageData: "MANAGE_DATA_RESULT",
  bumpSequence: "BUMP_SEQUENCE_RESULT",
  manageBuyOffer: "MANAGE_BUY_OFFER_RESULT",
  pathPaymentStrictSend: "PATH_PAYMENT_STRICT_SEND_RESULT",
  createClaimableBalance: "CREATE_CLAIMABLE_BALANCE_RESULT",
  claimClaimableBalance: "CLAIM_CLAIMABLE_BALANCE_RESULT",
  beginSponsoringFutureReserves: "BEGIN_SPONSORING_FUTURE_RESERVES_RESULT",
  endSponsoringFutureReserves: "END_SPONSORING_FUTURE_RESERVES_RESULT",
  revokeSponsorship: "REVOKE_SPONSORSHIP_RESULT",
  clawback: "CLAWBACK_RESULT",
  clawbackClaimableBalance: "CLAWBACK_CLAIMABLE_BALANCE_RESULT",
  setTrustLineFlags: "SET_TRUST_LINE_FLAGS_RESULT",
  liquidityPoolDeposit: "LIQUIDITY_POOL_DEPOSIT_RESULT",
  liquidityPoolWithdraw: "LIQUIDITY_POOL_WITHDRAW_RESULT",
  invokeHostFunction: "INVOKE_HOST_FUNCTION_RESULT",
  extendFootprintTtl: "EXTEND_FOOTPRINT_TTL_RESULT",
  restoreFootprint: "RESTORE_FOOTPRINT_RESULT",
});

export const RESULT_CODE_ENUM_BY_OP_TYPE = Object.freeze({
  createAccount: xdr.CreateAccountResultCode,
  payment: xdr.PaymentResultCode,
  pathPaymentStrictReceive: xdr.PathPaymentStrictReceiveResultCode,
  manageSellOffer: xdr.ManageSellOfferResultCode,
  createPassiveSellOffer: xdr.ManageSellOfferResultCode,
  setOptions: xdr.SetOptionsResultCode,
  changeTrust: xdr.ChangeTrustResultCode,
  allowTrust: xdr.AllowTrustResultCode,
  accountMerge: xdr.AccountMergeResultCode,
  inflation: xdr.InflationResultCode,
  manageData: xdr.ManageDataResultCode,
  bumpSequence: xdr.BumpSequenceResultCode,
  manageBuyOffer: xdr.ManageBuyOfferResultCode,
  pathPaymentStrictSend: xdr.PathPaymentStrictSendResultCode,
  createClaimableBalance: xdr.CreateClaimableBalanceResultCode,
  claimClaimableBalance: xdr.ClaimClaimableBalanceResultCode,
  beginSponsoringFutureReserves: xdr.BeginSponsoringFutureReservesResultCode,
  endSponsoringFutureReserves: xdr.EndSponsoringFutureReservesResultCode,
  revokeSponsorship: xdr.RevokeSponsorshipResultCode,
  clawback: xdr.ClawbackResultCode,
  clawbackClaimableBalance: xdr.ClawbackClaimableBalanceResultCode,
  setTrustLineFlags: xdr.SetTrustLineFlagsResultCode,
  liquidityPoolDeposit: xdr.LiquidityPoolDepositResultCode,
  liquidityPoolWithdraw: xdr.LiquidityPoolWithdrawResultCode,
  invokeHostFunction: xdr.InvokeHostFunctionResultCode,
  extendFootprintTtl: xdr.ExtendFootprintTtlResultCode,
  restoreFootprint: xdr.RestoreFootprintResultCode,
});

export const CANONICAL_TRANSACTION_RESULT_CODES = Object.freeze({
  txFeeBumpInnerSuccess: "txFEE_BUMP_INNER_SUCCESS",
  txSuccess: "txSUCCESS",
  txFailed: "txFAILED",
  txTooEarly: "txTOO_EARLY",
  txTooLate: "txTOO_LATE",
  txMissingOperation: "txMISSING_OPERATION",
  txBadSeq: "txBAD_SEQ",
  txBadAuth: "txBAD_AUTH",
  txInsufficientBalance: "txINSUFFICIENT_BALANCE",
  txNoAccount: "txNO_ACCOUNT",
  txInsufficientFee: "txINSUFFICIENT_FEE",
  txBadAuthExtra: "txBAD_AUTH_EXTRA",
  txInternalError: "txINTERNAL_ERROR",
  txNotSupported: "txNOT_SUPPORTED",
  txFeeBumpInnerFailed: "txFEE_BUMP_INNER_FAILED",
  txBadSponsorship: "txBAD_SPONSORSHIP",
  txBadMinSeqAgeOrGap: "txBAD_MIN_SEQ_AGE_OR_GAP",
  txMalformed: "txMALFORMED",
  txSorobanInvalid: "txSOROBAN_INVALID",
  txFrozenKeyAccessed: "txFROZEN_KEY_ACCESSED",
});

export function mapOperationType(opType) {
  const mapped = CANONICAL_OPERATION_TYPES[opType];
  if (!mapped) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "unknown_operation_type",
      `unknown OperationType discriminant "${String(opType)}"`,
      "failed",
    );
  }
  return mapped;
}

export function mapOperationResultCode(code) {
  const mapped = CANONICAL_OPERATION_RESULT_CODES[code];
  if (!mapped) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "unknown_op_result_code",
      `unknown OperationResultCode discriminant "${String(code)}"`,
      "failed",
    );
  }
  return mapped;
}

export function mapOperationResultTrType(trType) {
  const mapped = CANONICAL_OPERATION_RESULT_TR_TYPES[trType];
  if (!mapped) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "unknown_op_result_tr",
      `unknown OperationResultTr discriminant "${String(trType)}"`,
      "failed",
    );
  }
  return mapped;
}

export function mapTransactionResultCode(code) {
  const mapped = CANONICAL_TRANSACTION_RESULT_CODES[code];
  if (!mapped) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "unknown_tx_result_code",
      `unknown TransactionResultCode discriminant "${String(code)}"`,
      "failed",
    );
  }
  return mapped;
}

export function formatOperationResultEntry(opRes) {
  if (!opRes || typeof opRes !== "object") {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "invalid_op_result",
      "OperationResult must be an object",
      "failed",
    );
  }
  const outerStr = mapOperationResultCode(opRes.type);
  if (opRes.type !== "opInner") {
    return outerStr;
  }
  const tr = opRes.tr;
  if (!tr || typeof tr !== "object") {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "nil_op_result_tr",
      "opINNER OperationResult has missing tr payload",
      "failed",
    );
  }
  const trStr = mapOperationResultTrType(tr.type);
  const codeEnum = RESULT_CODE_ENUM_BY_OP_TYPE[tr.type];
  const innerResult = tr.value;
  if (!innerResult || typeof innerResult !== "object") {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "nil_inner_op_result",
      `OperationResultTr "${tr.type}" has missing inner result`,
      "failed",
    );
  }
  const innerEnumVal = codeEnum ? codeEnum[innerResult.type] : undefined;
  if (!innerEnumVal || typeof innerEnumVal.value !== "number") {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "unknown_inner_op_result_code",
      `unknown inner result code "${String(innerResult.type)}" for OperationResultTr "${tr.type}"`,
      "failed",
    );
  }
  return `${outerStr}:${trStr}:${innerEnumVal.value}`;
}
