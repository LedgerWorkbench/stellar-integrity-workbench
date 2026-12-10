package adapter

import (
	"fmt"

	"github.com/stellar/go-stellar-sdk/xdr"
)

// CanonicalOperationTypes maps every Stellar XDR OperationType discriminant (0..26)
// from github.com/stellar/go-stellar-sdk@v0.9.0 (xdr/xdr_generated.go),
// @stellar/stellar-sdk@17.4.0, and stellar-xdr@30.0.0 to a stable canonical name.
var CanonicalOperationTypes = map[int32]string{
	0:  "CREATE_ACCOUNT",
	1:  "PAYMENT",
	2:  "PATH_PAYMENT_STRICT_RECEIVE",
	3:  "MANAGE_SELL_OFFER",
	4:  "CREATE_PASSIVE_SELL_OFFER",
	5:  "SET_OPTIONS",
	6:  "CHANGE_TRUST",
	7:  "ALLOW_TRUST",
	8:  "ACCOUNT_MERGE",
	9:  "INFLATION",
	10: "MANAGE_DATA",
	11: "BUMP_SEQUENCE",
	12: "MANAGE_BUY_OFFER",
	13: "PATH_PAYMENT_STRICT_SEND",
	14: "CREATE_CLAIMABLE_BALANCE",
	15: "CLAIM_CLAIMABLE_BALANCE",
	16: "BEGIN_SPONSORING_FUTURE_RESERVES",
	17: "END_SPONSORING_FUTURE_RESERVES",
	18: "REVOKE_SPONSORSHIP",
	19: "CLAWBACK",
	20: "CLAWBACK_CLAIMABLE_BALANCE",
	21: "SET_TRUST_LINE_FLAGS",
	22: "LIQUIDITY_POOL_DEPOSIT",
	23: "LIQUIDITY_POOL_WITHDRAW",
	24: "INVOKE_HOST_FUNCTION",
	25: "EXTEND_FOOTPRINT_TTL",
	26: "RESTORE_FOOTPRINT",
}

// CanonicalOperationResultCodes maps every Stellar XDR OperationResultCode
// discriminant (-6..0) to a stable canonical string.
var CanonicalOperationResultCodes = map[int32]string{
	0:  "opINNER",
	-1: "opBAD_AUTH",
	-2: "opNO_ACCOUNT",
	-3: "opNOT_SUPPORTED",
	-4: "opTOO_MANY_SUBENTRIES",
	-5: "opEXCEEDED_WORK_LIMIT",
	-6: "opTOO_MANY_SPONSORING",
}

// CanonicalOperationResultTrTypes maps every Stellar XDR OperationResultTr
// union discriminant (switched on OperationType 0..26) to its canonical arm name.
var CanonicalOperationResultTrTypes = map[int32]string{
	0:  "CREATE_ACCOUNT_RESULT",
	1:  "PAYMENT_RESULT",
	2:  "PATH_PAYMENT_STRICT_RECEIVE_RESULT",
	3:  "MANAGE_SELL_OFFER_RESULT",
	4:  "CREATE_PASSIVE_SELL_OFFER_RESULT",
	5:  "SET_OPTIONS_RESULT",
	6:  "CHANGE_TRUST_RESULT",
	7:  "ALLOW_TRUST_RESULT",
	8:  "ACCOUNT_MERGE_RESULT",
	9:  "INFLATION_RESULT",
	10: "MANAGE_DATA_RESULT",
	11: "BUMP_SEQUENCE_RESULT",
	12: "MANAGE_BUY_OFFER_RESULT",
	13: "PATH_PAYMENT_STRICT_SEND_RESULT",
	14: "CREATE_CLAIMABLE_BALANCE_RESULT",
	15: "CLAIM_CLAIMABLE_BALANCE_RESULT",
	16: "BEGIN_SPONSORING_FUTURE_RESERVES_RESULT",
	17: "END_SPONSORING_FUTURE_RESERVES_RESULT",
	18: "REVOKE_SPONSORSHIP_RESULT",
	19: "CLAWBACK_RESULT",
	20: "CLAWBACK_CLAIMABLE_BALANCE_RESULT",
	21: "SET_TRUST_LINE_FLAGS_RESULT",
	22: "LIQUIDITY_POOL_DEPOSIT_RESULT",
	23: "LIQUIDITY_POOL_WITHDRAW_RESULT",
	24: "INVOKE_HOST_FUNCTION_RESULT",
	25: "EXTEND_FOOTPRINT_TTL_RESULT",
	26: "RESTORE_FOOTPRINT_RESULT",
}

// CanonicalTransactionResultCodes maps every Stellar XDR TransactionResultCode
// discriminant (-18..1) to its stable canonical string.
var CanonicalTransactionResultCodes = map[int32]string{
	1:   "txFEE_BUMP_INNER_SUCCESS",
	0:   "txSUCCESS",
	-1:  "txFAILED",
	-2:  "txTOO_EARLY",
	-3:  "txTOO_LATE",
	-4:  "txMISSING_OPERATION",
	-5:  "txBAD_SEQ",
	-6:  "txBAD_AUTH",
	-7:  "txINSUFFICIENT_BALANCE",
	-8:  "txNO_ACCOUNT",
	-9:  "txINSUFFICIENT_FEE",
	-10: "txBAD_AUTH_EXTRA",
	-11: "txINTERNAL_ERROR",
	-12: "txNOT_SUPPORTED",
	-13: "txFEE_BUMP_INNER_FAILED",
	-14: "txBAD_SPONSORSHIP",
	-15: "txBAD_MIN_SEQ_AGE_OR_GAP",
	-16: "txMALFORMED",
	-17: "txSOROBAN_INVALID",
	-18: "txFROZEN_KEY_ACCESSED",
}

var (
	validCanonicalOpTypes        = invertCanonicalMap(CanonicalOperationTypes)
	validCanonicalTxResultCodes  = invertCanonicalMap(CanonicalTransactionResultCodes)
	validCanonicalOpResultCodes  = invertCanonicalMap(CanonicalOperationResultCodes)
	validCanonicalOpResultTrArms = invertCanonicalMap(CanonicalOperationResultTrTypes)
)

func invertCanonicalMap(m map[int32]string) map[string]int32 {
	out := make(map[string]int32, len(m))
	for k, v := range m {
		out[v] = k
	}
	return out
}

// MapOperationType returns the canonical string for an XDR OperationType discriminant.
func MapOperationType(opType xdr.OperationType) (string, error) {
	v, ok := CanonicalOperationTypes[int32(opType)]
	if !ok {
		return "", fmt.Errorf("%w: unknown OperationType discriminant %d", ErrInvalidResult, int32(opType))
	}
	return v, nil
}

// MapOperationResultCode returns the canonical string for an XDR OperationResultCode discriminant.
func MapOperationResultCode(code xdr.OperationResultCode) (string, error) {
	v, ok := CanonicalOperationResultCodes[int32(code)]
	if !ok {
		return "", fmt.Errorf("%w: unknown OperationResultCode discriminant %d", ErrInvalidResult, int32(code))
	}
	return v, nil
}

// MapOperationResultTrType returns the canonical arm name for an XDR OperationResultTr discriminant.
func MapOperationResultTrType(opType xdr.OperationType) (string, error) {
	v, ok := CanonicalOperationResultTrTypes[int32(opType)]
	if !ok {
		return "", fmt.Errorf("%w: unknown OperationResultTr discriminant %d", ErrInvalidResult, int32(opType))
	}
	return v, nil
}

// MapTransactionResultCode returns the canonical string for an XDR TransactionResultCode discriminant.
func MapTransactionResultCode(code xdr.TransactionResultCode) (string, error) {
	v, ok := CanonicalTransactionResultCodes[int32(code)]
	if !ok {
		return "", fmt.Errorf("%w: unknown TransactionResultCode discriminant %d", ErrInvalidResult, int32(code))
	}
	return v, nil
}

// FormatOperationResultEntry formats an OperationResult into its canonical ops-1 string:
// either a non-inner OperationResultCode (e.g. "opBAD_AUTH") or
// "opINNER:<CanonicalOperationResultTr>:<int32_inner_code>".
func FormatOperationResultEntry(code xdr.OperationResultCode, trType xdr.OperationType, innerCode int32) (string, error) {
	cStr, err := MapOperationResultCode(code)
	if err != nil {
		return "", err
	}
	if code != xdr.OperationResultCodeOpInner {
		return cStr, nil
	}
	trStr, err := MapOperationResultTrType(trType)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s:%s:%d", cStr, trStr, innerCode), nil
}
