#[cfg(test)]
use crate::protocol::{AdapterError, EXIT_DECODE_ERROR};
use stellar_xdr::{
    OperationResult, OperationResultCode, OperationResultTr, OperationType, TransactionResultCode,
};

pub fn map_operation_type(op_type: OperationType) -> &'static str {
    match op_type {
        OperationType::CreateAccount => "CREATE_ACCOUNT",
        OperationType::Payment => "PAYMENT",
        OperationType::PathPaymentStrictReceive => "PATH_PAYMENT_STRICT_RECEIVE",
        OperationType::ManageSellOffer => "MANAGE_SELL_OFFER",
        OperationType::CreatePassiveSellOffer => "CREATE_PASSIVE_SELL_OFFER",
        OperationType::SetOptions => "SET_OPTIONS",
        OperationType::ChangeTrust => "CHANGE_TRUST",
        OperationType::AllowTrust => "ALLOW_TRUST",
        OperationType::AccountMerge => "ACCOUNT_MERGE",
        OperationType::Inflation => "INFLATION",
        OperationType::ManageData => "MANAGE_DATA",
        OperationType::BumpSequence => "BUMP_SEQUENCE",
        OperationType::ManageBuyOffer => "MANAGE_BUY_OFFER",
        OperationType::PathPaymentStrictSend => "PATH_PAYMENT_STRICT_SEND",
        OperationType::CreateClaimableBalance => "CREATE_CLAIMABLE_BALANCE",
        OperationType::ClaimClaimableBalance => "CLAIM_CLAIMABLE_BALANCE",
        OperationType::BeginSponsoringFutureReserves => "BEGIN_SPONSORING_FUTURE_RESERVES",
        OperationType::EndSponsoringFutureReserves => "END_SPONSORING_FUTURE_RESERVES",
        OperationType::RevokeSponsorship => "REVOKE_SPONSORSHIP",
        OperationType::Clawback => "CLAWBACK",
        OperationType::ClawbackClaimableBalance => "CLAWBACK_CLAIMABLE_BALANCE",
        OperationType::SetTrustLineFlags => "SET_TRUST_LINE_FLAGS",
        OperationType::LiquidityPoolDeposit => "LIQUIDITY_POOL_DEPOSIT",
        OperationType::LiquidityPoolWithdraw => "LIQUIDITY_POOL_WITHDRAW",
        OperationType::InvokeHostFunction => "INVOKE_HOST_FUNCTION",
        OperationType::ExtendFootprintTtl => "EXTEND_FOOTPRINT_TTL",
        OperationType::RestoreFootprint => "RESTORE_FOOTPRINT",
    }
}

#[cfg(test)]
pub fn map_operation_type_i32(discriminant: i32) -> Result<&'static str, AdapterError> {
    let op_type = OperationType::try_from(discriminant).map_err(|_| {
        AdapterError::new(
            EXIT_DECODE_ERROR,
            "decode",
            "unknown_operation_type",
            format!("unknown OperationType discriminant {discriminant}"),
            "invalid_input",
        )
    })?;
    Ok(map_operation_type(op_type))
}

pub fn map_operation_result_code(code: OperationResultCode) -> &'static str {
    match code {
        OperationResultCode::OpInner => "opINNER",
        OperationResultCode::OpBadAuth => "opBAD_AUTH",
        OperationResultCode::OpNoAccount => "opNO_ACCOUNT",
        OperationResultCode::OpNotSupported => "opNOT_SUPPORTED",
        OperationResultCode::OpTooManySubentries => "opTOO_MANY_SUBENTRIES",
        OperationResultCode::OpExceededWorkLimit => "opEXCEEDED_WORK_LIMIT",
        OperationResultCode::OpTooManySponsoring => "opTOO_MANY_SPONSORING",
    }
}

#[cfg(test)]
pub fn map_operation_result_code_i32(discriminant: i32) -> Result<&'static str, AdapterError> {
    let code = OperationResultCode::try_from(discriminant).map_err(|_| {
        AdapterError::new(
            EXIT_DECODE_ERROR,
            "decode",
            "unknown_op_result_code",
            format!("unknown OperationResultCode discriminant {discriminant}"),
            "invalid_input",
        )
    })?;
    Ok(map_operation_result_code(code))
}

pub fn map_operation_result_tr_type(op_type: OperationType) -> &'static str {
    match op_type {
        OperationType::CreateAccount => "CREATE_ACCOUNT_RESULT",
        OperationType::Payment => "PAYMENT_RESULT",
        OperationType::PathPaymentStrictReceive => "PATH_PAYMENT_STRICT_RECEIVE_RESULT",
        OperationType::ManageSellOffer => "MANAGE_SELL_OFFER_RESULT",
        OperationType::CreatePassiveSellOffer => "CREATE_PASSIVE_SELL_OFFER_RESULT",
        OperationType::SetOptions => "SET_OPTIONS_RESULT",
        OperationType::ChangeTrust => "CHANGE_TRUST_RESULT",
        OperationType::AllowTrust => "ALLOW_TRUST_RESULT",
        OperationType::AccountMerge => "ACCOUNT_MERGE_RESULT",
        OperationType::Inflation => "INFLATION_RESULT",
        OperationType::ManageData => "MANAGE_DATA_RESULT",
        OperationType::BumpSequence => "BUMP_SEQUENCE_RESULT",
        OperationType::ManageBuyOffer => "MANAGE_BUY_OFFER_RESULT",
        OperationType::PathPaymentStrictSend => "PATH_PAYMENT_STRICT_SEND_RESULT",
        OperationType::CreateClaimableBalance => "CREATE_CLAIMABLE_BALANCE_RESULT",
        OperationType::ClaimClaimableBalance => "CLAIM_CLAIMABLE_BALANCE_RESULT",
        OperationType::BeginSponsoringFutureReserves => "BEGIN_SPONSORING_FUTURE_RESERVES_RESULT",
        OperationType::EndSponsoringFutureReserves => "END_SPONSORING_FUTURE_RESERVES_RESULT",
        OperationType::RevokeSponsorship => "REVOKE_SPONSORSHIP_RESULT",
        OperationType::Clawback => "CLAWBACK_RESULT",
        OperationType::ClawbackClaimableBalance => "CLAWBACK_CLAIMABLE_BALANCE_RESULT",
        OperationType::SetTrustLineFlags => "SET_TRUST_LINE_FLAGS_RESULT",
        OperationType::LiquidityPoolDeposit => "LIQUIDITY_POOL_DEPOSIT_RESULT",
        OperationType::LiquidityPoolWithdraw => "LIQUIDITY_POOL_WITHDRAW_RESULT",
        OperationType::InvokeHostFunction => "INVOKE_HOST_FUNCTION_RESULT",
        OperationType::ExtendFootprintTtl => "EXTEND_FOOTPRINT_TTL_RESULT",
        OperationType::RestoreFootprint => "RESTORE_FOOTPRINT_RESULT",
    }
}

#[cfg(test)]
pub fn map_operation_result_tr_type_i32(discriminant: i32) -> Result<&'static str, AdapterError> {
    let op_type = OperationType::try_from(discriminant).map_err(|_| {
        AdapterError::new(
            EXIT_DECODE_ERROR,
            "decode",
            "unknown_op_result_tr",
            format!("unknown OperationResultTr discriminant {discriminant}"),
            "invalid_input",
        )
    })?;
    Ok(map_operation_result_tr_type(op_type))
}

pub fn map_transaction_result_code(code: TransactionResultCode) -> &'static str {
    match code {
        TransactionResultCode::TxFeeBumpInnerSuccess => "txFEE_BUMP_INNER_SUCCESS",
        TransactionResultCode::TxSuccess => "txSUCCESS",
        TransactionResultCode::TxFailed => "txFAILED",
        TransactionResultCode::TxTooEarly => "txTOO_EARLY",
        TransactionResultCode::TxTooLate => "txTOO_LATE",
        TransactionResultCode::TxMissingOperation => "txMISSING_OPERATION",
        TransactionResultCode::TxBadSeq => "txBAD_SEQ",
        TransactionResultCode::TxBadAuth => "txBAD_AUTH",
        TransactionResultCode::TxInsufficientBalance => "txINSUFFICIENT_BALANCE",
        TransactionResultCode::TxNoAccount => "txNO_ACCOUNT",
        TransactionResultCode::TxInsufficientFee => "txINSUFFICIENT_FEE",
        TransactionResultCode::TxBadAuthExtra => "txBAD_AUTH_EXTRA",
        TransactionResultCode::TxInternalError => "txINTERNAL_ERROR",
        TransactionResultCode::TxNotSupported => "txNOT_SUPPORTED",
        TransactionResultCode::TxFeeBumpInnerFailed => "txFEE_BUMP_INNER_FAILED",
        TransactionResultCode::TxBadSponsorship => "txBAD_SPONSORSHIP",
        TransactionResultCode::TxBadMinSeqAgeOrGap => "txBAD_MIN_SEQ_AGE_OR_GAP",
        TransactionResultCode::TxMalformed => "txMALFORMED",
        TransactionResultCode::TxSorobanInvalid => "txSOROBAN_INVALID",
        TransactionResultCode::TxFrozenKeyAccessed => "txFROZEN_KEY_ACCESSED",
    }
}

#[cfg(test)]
pub fn map_transaction_result_code_i32(discriminant: i32) -> Result<&'static str, AdapterError> {
    let code = TransactionResultCode::try_from(discriminant).map_err(|_| {
        AdapterError::new(
            EXIT_DECODE_ERROR,
            "decode",
            "unknown_tx_result_code",
            format!("unknown TransactionResultCode discriminant {discriminant}"),
            "invalid_input",
        )
    })?;
    Ok(map_transaction_result_code(code))
}

fn inner_result_code_i32(tr: &OperationResultTr) -> i32 {
    match tr {
        OperationResultTr::CreateAccount(r) => r.discriminant() as i32,
        OperationResultTr::Payment(r) => r.discriminant() as i32,
        OperationResultTr::PathPaymentStrictReceive(r) => r.discriminant() as i32,
        OperationResultTr::ManageSellOffer(r) => r.discriminant() as i32,
        OperationResultTr::CreatePassiveSellOffer(r) => r.discriminant() as i32,
        OperationResultTr::SetOptions(r) => r.discriminant() as i32,
        OperationResultTr::ChangeTrust(r) => r.discriminant() as i32,
        OperationResultTr::AllowTrust(r) => r.discriminant() as i32,
        OperationResultTr::AccountMerge(r) => r.discriminant() as i32,
        OperationResultTr::Inflation(r) => r.discriminant() as i32,
        OperationResultTr::ManageData(r) => r.discriminant() as i32,
        OperationResultTr::BumpSequence(r) => r.discriminant() as i32,
        OperationResultTr::ManageBuyOffer(r) => r.discriminant() as i32,
        OperationResultTr::PathPaymentStrictSend(r) => r.discriminant() as i32,
        OperationResultTr::CreateClaimableBalance(r) => r.discriminant() as i32,
        OperationResultTr::ClaimClaimableBalance(r) => r.discriminant() as i32,
        OperationResultTr::BeginSponsoringFutureReserves(r) => r.discriminant() as i32,
        OperationResultTr::EndSponsoringFutureReserves(r) => r.discriminant() as i32,
        OperationResultTr::RevokeSponsorship(r) => r.discriminant() as i32,
        OperationResultTr::Clawback(r) => r.discriminant() as i32,
        OperationResultTr::ClawbackClaimableBalance(r) => r.discriminant() as i32,
        OperationResultTr::SetTrustLineFlags(r) => r.discriminant() as i32,
        OperationResultTr::LiquidityPoolDeposit(r) => r.discriminant() as i32,
        OperationResultTr::LiquidityPoolWithdraw(r) => r.discriminant() as i32,
        OperationResultTr::InvokeHostFunction(r) => r.discriminant() as i32,
        OperationResultTr::ExtendFootprintTtl(r) => r.discriminant() as i32,
        OperationResultTr::RestoreFootprint(r) => r.discriminant() as i32,
    }
}

pub fn format_operation_result_entry(op_res: &OperationResult) -> String {
    match op_res {
        OperationResult::OpInner(tr) => {
            let tr_str = map_operation_result_tr_type(tr.discriminant());
            let inner_code = inner_result_code_i32(tr);
            format!("opINNER:{tr_str}:{inner_code}")
        }
        other => map_operation_result_code(other.discriminant()).to_string(),
    }
}
