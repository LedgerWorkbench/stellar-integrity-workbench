use crate::protocol::{AdapterError, EXIT_DECODE_ERROR};
use stellar_xdr::{
    GeneralizedTransactionSet, LedgerCloseMeta, Limits, ReadXdr, TransactionPhase,
    TransactionResultMeta, TransactionResultMetaV1, TransactionResultPair, TransactionResultResult,
    TxSetComponent,
};

pub const DEFAULT_XDR_DEPTH_LIMIT: u32 = 500;

pub fn decode_ledger_close_meta(raw_bytes: &[u8]) -> Result<LedgerCloseMeta, AdapterError> {
    if raw_bytes.len() < 4 {
        return Err(AdapterError::new(
            EXIT_DECODE_ERROR,
            "decode",
            "xdr_truncated_discriminant",
            format!("LedgerCloseMeta XDR too short ({} bytes)", raw_bytes.len()),
            "invalid_input",
        ));
    }

    let outer_variant =
        i32::from_be_bytes([raw_bytes[0], raw_bytes[1], raw_bytes[2], raw_bytes[3]]);
    if !matches!(outer_variant, 0..=2) {
        return Err(AdapterError::new(
            EXIT_DECODE_ERROR,
            "decode",
            "unsupported_outer_variant",
            format!(
                "unsupported LedgerCloseMeta outer variant {outer_variant} (supported: 0, 1, 2)"
            ),
            "unsupported_type",
        ));
    }

    let limits = Limits {
        depth: DEFAULT_XDR_DEPTH_LIMIT,
        len: raw_bytes.len(),
    };

    let lcm = LedgerCloseMeta::from_xdr(raw_bytes, limits).map_err(|e| {
        AdapterError::new(
            EXIT_DECODE_ERROR,
            "decode",
            "xdr_decode_failed",
            format!("failed to decode LedgerCloseMeta XDR: {e}"),
            "invalid_input",
        )
    })?;

    validate_lcm_structure(&lcm)?;
    Ok(lcm)
}

fn validate_lcm_structure(lcm: &LedgerCloseMeta) -> Result<(), AdapterError> {
    match lcm {
        LedgerCloseMeta::V0(v0) => {
            let tx_count = v0.tx_set.txs.len();
            let proc_count = v0.tx_processing.len();
            if tx_count != proc_count {
                return Err(AdapterError::new(
                    EXIT_DECODE_ERROR,
                    "decode",
                    "tx_processing_count_mismatch",
                    format!(
                        "V0 tx_set count ({tx_count}) does not match tx_processing count ({proc_count})"
                    ),
                    "invalid_input",
                ));
            }
            Ok(())
        }
        LedgerCloseMeta::V1(v1) => {
            let tx_count = count_generalized_tx_set(&v1.tx_set)?;
            let proc_count = v1.tx_processing.len();
            if tx_count != proc_count {
                return Err(AdapterError::new(
                    EXIT_DECODE_ERROR,
                    "decode",
                    "tx_processing_count_mismatch",
                    format!(
                        "V1 tx_set count ({tx_count}) does not match tx_processing count ({proc_count})"
                    ),
                    "invalid_input",
                ));
            }
            Ok(())
        }
        LedgerCloseMeta::V2(v2) => {
            let tx_count = count_generalized_tx_set(&v2.tx_set)?;
            let proc_count = v2.tx_processing.len();
            if tx_count != proc_count {
                return Err(AdapterError::new(
                    EXIT_DECODE_ERROR,
                    "decode",
                    "tx_processing_count_mismatch",
                    format!(
                        "V2 tx_set count ({tx_count}) does not match tx_processing count ({proc_count})"
                    ),
                    "invalid_input",
                ));
            }
            Ok(())
        }
    }
}

fn count_generalized_tx_set(tx_set: &GeneralizedTransactionSet) -> Result<usize, AdapterError> {
    match tx_set {
        GeneralizedTransactionSet::V1(v1) => {
            let mut total: usize = 0;
            for phase in v1.phases.iter() {
                match phase {
                    TransactionPhase::V0(components) => {
                        for comp in components.iter() {
                            match comp {
                                TxSetComponent::TxsetCompTxsMaybeDiscountedFee(inner) => {
                                    total =
                                        total.checked_add(inner.txs.len()).ok_or_else(|| {
                                            AdapterError::new(
                                                EXIT_DECODE_ERROR,
                                                "decode",
                                                "tx_count_overflow",
                                                "transaction count overflow",
                                                "invalid_input",
                                            )
                                        })?;
                                }
                            }
                        }
                    }
                    TransactionPhase::V1(parallel) => {
                        for stage in parallel.execution_stages.iter() {
                            for cluster in stage.iter() {
                                total = total.checked_add(cluster.len()).ok_or_else(|| {
                                    AdapterError::new(
                                        EXIT_DECODE_ERROR,
                                        "decode",
                                        "tx_count_overflow",
                                        "transaction count overflow",
                                        "invalid_input",
                                    )
                                })?;
                            }
                        }
                    }
                }
            }
            Ok(total)
        }
    }
}

pub fn is_tx_result_success(pair: &TransactionResultPair) -> bool {
    matches!(
        pair.result.result,
        TransactionResultResult::TxSuccess(_) | TransactionResultResult::TxFeeBumpInnerSuccess(_)
    )
}

pub fn tx_result_pair_v0_v1(meta: &TransactionResultMeta) -> &TransactionResultPair {
    &meta.result
}

pub fn tx_result_pair_v2(meta: &TransactionResultMetaV1) -> &TransactionResultPair {
    &meta.result
}
