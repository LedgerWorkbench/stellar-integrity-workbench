use crate::op_enums::{
    format_operation_result_entry, map_operation_type, map_transaction_result_code,
};
use crate::projection::LedgerProjection;
use crate::protocol::{AdapterError, EXIT_DECODE_ERROR};
use serde::Serialize;
use std::collections::BTreeMap;
use stellar_xdr::{
    FeeBumpTransactionInnerTx, GeneralizedTransactionSet, InnerTransactionResultResult,
    LedgerCloseMeta, LedgerHeaderHistoryEntry, MuxedAccount, Operation, OperationResult,
    TransactionEnvelope, TransactionMeta, TransactionPhase, TransactionResultPair,
    TransactionResultResult, TxSetComponent,
};

pub const OPERATION_PROJECTION_VERSION: &str = "ops-1";
pub const MAX_PROJECTED_OPERATION_TXS: usize = 32;
pub const MAX_PROJECTED_OPERATIONS_TOTAL: usize = 200;
pub const MAX_OPERATION_PROJECTION_BYTES: usize = 24576;

#[derive(Debug, Clone, Serialize, PartialEq, Eq)]
pub struct EnvelopeTypeCounts {
    pub tx_v0: u32,
    pub tx: u32,
    pub fee_bump: u32,
}

#[derive(Debug, Clone, Serialize, PartialEq, Eq)]
pub struct TxSetSummaryProjection {
    pub envelope_count: u32,
    pub envelope_type_counts: EnvelopeTypeCounts,
    pub muxed_source_count: u32,
    pub op_type_counts: BTreeMap<String, u32>,
}

#[derive(Debug, Clone, Serialize, PartialEq, Eq)]
pub struct OperationTxProcessingEntry {
    pub tx_hash: String,
    pub tx_result_code: String,
    pub has_inner_result: bool,
    pub inner_tx_result_code: Option<String>,
    pub tx_meta_version: i32,
    pub op_meta_count: u32,
    pub op_result_codes: Vec<String>,
}

#[derive(Debug, Clone, Serialize, PartialEq, Eq)]
pub struct OperationSemanticProjection {
    pub projection_version: String,
    pub xdr_type: String,
    pub outer_variant: u32,
    pub ledger: LedgerProjection,
    pub tx_set_summary: TxSetSummaryProjection,
    pub tx_processing: Vec<OperationTxProcessingEntry>,
}

#[derive(Default)]
pub struct OpProjectionObservers<'a> {
    pub on_summary_start: Option<&'a mut dyn FnMut()>,
    pub on_tx_processing_start: Option<&'a mut dyn FnMut()>,
    pub on_tx_result_mapping_start: Option<&'a mut dyn FnMut()>,
    pub max_bytes_override: Option<usize>,
}

pub fn build_operation_projection(
    lcm: &LedgerCloseMeta,
) -> Result<OperationSemanticProjection, AdapterError> {
    build_operation_projection_with_observers(lcm, &mut OpProjectionObservers::default())
}

pub fn build_operation_projection_with_observers(
    lcm: &LedgerCloseMeta,
    observers: &mut OpProjectionObservers<'_>,
) -> Result<OperationSemanticProjection, AdapterError> {
    // Count all transaction-set envelopes without applying the 32-entry
    // tx_processing limit; ensure the count fits u32.
    let envelope_count = count_tx_set_envelopes(lcm)?;

    let (outer_variant, header_entry) = match lcm {
        LedgerCloseMeta::V0(v0) => (0_u32, &v0.ledger_header),
        LedgerCloseMeta::V1(v1) => (1_u32, &v1.ledger_header),
        LedgerCloseMeta::V2(v2) => (2_u32, &v2.ledger_header),
    };

    let ledger = extract_ledger_projection(header_entry)?;
    let tx_set_summary = build_tx_set_summary(lcm, envelope_count, observers)?;
    let tx_processing = build_tx_processing_entries(lcm, observers)?;

    let projection = OperationSemanticProjection {
        projection_version: OPERATION_PROJECTION_VERSION.to_string(),
        xdr_type: "LedgerCloseMeta".to_string(),
        outer_variant,
        ledger,
        tx_set_summary,
        tx_processing,
    };

    let max_bytes = observers
        .max_bytes_override
        .unwrap_or(MAX_OPERATION_PROJECTION_BYTES);
    let encoded = serde_json::to_vec(&projection).map_err(|e| {
        AdapterError::new(
            EXIT_DECODE_ERROR,
            "projection",
            "projection_serialize_failed",
            format!("failed to serialize ops-1 projection: {e}"),
            "success",
        )
    })?;
    if encoded.len() > max_bytes {
        return Err(AdapterError::new(
            EXIT_DECODE_ERROR,
            "projection",
            "projection_limit_exceeded",
            format!(
                "ops-1 projection size {} bytes exceeds MaxOperationProjectionBytes ({max_bytes})",
                encoded.len()
            ),
            "success",
        ));
    }

    Ok(projection)
}

fn extract_ledger_projection(
    header_entry: &LedgerHeaderHistoryEntry,
) -> Result<LedgerProjection, AdapterError> {
    let close_time_unix =
        i64::try_from(header_entry.header.scp_value.close_time.0).map_err(|_| {
            AdapterError::new(
                EXIT_DECODE_ERROR,
                "projection",
                "close_time_overflow",
                "scp_value.close_time exceeds i64 range",
                "invalid_input",
            )
        })?;

    Ok(LedgerProjection {
        sequence: header_entry.header.ledger_seq,
        protocol_version: header_entry.header.ledger_version,
        close_time_unix,
        ledger_hash: hex::encode(header_entry.hash.0),
        previous_ledger_hash: hex::encode(header_entry.header.previous_ledger_hash.0),
    })
}

fn count_tx_set_envelopes(lcm: &LedgerCloseMeta) -> Result<u32, AdapterError> {
    match lcm {
        LedgerCloseMeta::V0(v0) => u32::try_from(v0.tx_set.txs.len()).map_err(|_| {
            AdapterError::new(
                EXIT_DECODE_ERROR,
                "decode",
                "tx_count_overflow",
                "transaction count exceeds u32 range",
                "invalid_input",
            )
        }),
        LedgerCloseMeta::V1(v1) => count_generalized_envelopes(&v1.tx_set),
        LedgerCloseMeta::V2(v2) => count_generalized_envelopes(&v2.tx_set),
    }
}

fn count_generalized_envelopes(tx_set: &GeneralizedTransactionSet) -> Result<u32, AdapterError> {
    let GeneralizedTransactionSet::V1(v1) = tx_set;
    let mut count: usize = 0;
    for phase in v1.phases.iter() {
        match phase {
            TransactionPhase::V0(components) => {
                for comp in components.iter() {
                    let TxSetComponent::TxsetCompTxsMaybeDiscountedFee(inner) = comp;
                    count = count.checked_add(inner.txs.len()).ok_or_else(|| {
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
            TransactionPhase::V1(parallel) => {
                for stage in parallel.execution_stages.iter() {
                    for cluster in stage.iter() {
                        count = count.checked_add(cluster.len()).ok_or_else(|| {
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
    u32::try_from(count).map_err(|_| {
        AdapterError::new(
            EXIT_DECODE_ERROR,
            "decode",
            "tx_count_overflow",
            "transaction count exceeds u32 range",
            "invalid_input",
        )
    })
}

fn for_each_tx_set_envelope<F>(lcm: &LedgerCloseMeta, mut f: F) -> Result<(), AdapterError>
where
    F: FnMut(&TransactionEnvelope) -> Result<(), AdapterError>,
{
    match lcm {
        LedgerCloseMeta::V0(v0) => {
            for env in v0.tx_set.txs.iter() {
                f(env)?;
            }
            Ok(())
        }
        LedgerCloseMeta::V1(v1) => for_each_generalized_envelope(&v1.tx_set, f),
        LedgerCloseMeta::V2(v2) => for_each_generalized_envelope(&v2.tx_set, f),
    }
}

fn for_each_generalized_envelope<F>(
    tx_set: &GeneralizedTransactionSet,
    mut f: F,
) -> Result<(), AdapterError>
where
    F: FnMut(&TransactionEnvelope) -> Result<(), AdapterError>,
{
    let GeneralizedTransactionSet::V1(v1) = tx_set;
    for phase in v1.phases.iter() {
        match phase {
            TransactionPhase::V0(components) => {
                for comp in components.iter() {
                    let TxSetComponent::TxsetCompTxsMaybeDiscountedFee(inner) = comp;
                    for env in inner.txs.iter() {
                        f(env)?;
                    }
                }
            }
            TransactionPhase::V1(parallel) => {
                for stage in parallel.execution_stages.iter() {
                    for cluster in stage.iter() {
                        for env in cluster.iter() {
                            f(env)?;
                        }
                    }
                }
            }
        }
    }
    Ok(())
}

fn checked_inc_u32(val: &mut u32, label: &str) -> Result<(), AdapterError> {
    *val = val.checked_add(1).ok_or_else(|| {
        AdapterError::new(
            EXIT_DECODE_ERROR,
            "projection",
            "counter_overflow",
            format!("{label} exceeds u32 range"),
            "invalid_input",
        )
    })?;
    Ok(())
}

fn accumulate_ops(
    ops: &[Operation],
    muxed_source_count: &mut u32,
    op_type_counts: &mut BTreeMap<String, u32>,
) -> Result<(), AdapterError> {
    for op in ops {
        if matches!(op.source_account, Some(MuxedAccount::MuxedEd25519(_))) {
            checked_inc_u32(muxed_source_count, "muxed_source_count")?;
        }
        let op_name = map_operation_type(op.body.discriminant()).to_string();
        let entry = op_type_counts.entry(op_name).or_insert(0);
        checked_inc_u32(entry, "op_type_counts")?;
    }
    Ok(())
}

fn build_tx_set_summary(
    lcm: &LedgerCloseMeta,
    envelope_count: u32,
    observers: &mut OpProjectionObservers<'_>,
) -> Result<TxSetSummaryProjection, AdapterError> {
    if let Some(cb) = observers.on_summary_start.as_deref_mut() {
        cb();
    }

    let mut env_counts = EnvelopeTypeCounts {
        tx_v0: 0,
        tx: 0,
        fee_bump: 0,
    };
    let mut muxed_source_count: u32 = 0;
    let mut op_type_counts: BTreeMap<String, u32> = BTreeMap::new();

    for_each_tx_set_envelope(lcm, |env| match env {
        TransactionEnvelope::TxV0(v0) => {
            checked_inc_u32(&mut env_counts.tx_v0, "envelope_type_counts.tx_v0")?;
            accumulate_ops(
                v0.tx.operations.as_slice(),
                &mut muxed_source_count,
                &mut op_type_counts,
            )
        }
        TransactionEnvelope::Tx(v1) => {
            checked_inc_u32(&mut env_counts.tx, "envelope_type_counts.tx")?;
            if matches!(v1.tx.source_account, MuxedAccount::MuxedEd25519(_)) {
                checked_inc_u32(&mut muxed_source_count, "muxed_source_count")?;
            }
            accumulate_ops(
                v1.tx.operations.as_slice(),
                &mut muxed_source_count,
                &mut op_type_counts,
            )
        }
        TransactionEnvelope::TxFeeBump(fb) => {
            checked_inc_u32(&mut env_counts.fee_bump, "envelope_type_counts.fee_bump")?;
            if matches!(fb.tx.fee_source, MuxedAccount::MuxedEd25519(_)) {
                checked_inc_u32(&mut muxed_source_count, "muxed_source_count")?;
            }
            let FeeBumpTransactionInnerTx::Tx(inner_v1) = &fb.tx.inner_tx;
            if matches!(inner_v1.tx.source_account, MuxedAccount::MuxedEd25519(_)) {
                checked_inc_u32(&mut muxed_source_count, "muxed_source_count")?;
            }
            accumulate_ops(
                inner_v1.tx.operations.as_slice(),
                &mut muxed_source_count,
                &mut op_type_counts,
            )
        }
    })?;

    Ok(TxSetSummaryProjection {
        envelope_count,
        envelope_type_counts: env_counts,
        muxed_source_count,
        op_type_counts,
    })
}

struct InspectedTxProcessing<'a> {
    res_pair: &'a TransactionResultPair,
    tx_meta: &'a TransactionMeta,
    tx_result_code: String,
    has_inner_result: bool,
    inner_tx_result_code: Option<String>,
    op_results: &'a [OperationResult],
}

fn tx_processing_len(lcm: &LedgerCloseMeta) -> usize {
    match lcm {
        LedgerCloseMeta::V0(v0) => v0.tx_processing.len(),
        LedgerCloseMeta::V1(v1) => v1.tx_processing.len(),
        LedgerCloseMeta::V2(v2) => v2.tx_processing.len(),
    }
}

fn inspect_tx_processing_item<'a>(
    res_pair: &'a TransactionResultPair,
    tx_meta: &'a TransactionMeta,
) -> InspectedTxProcessing<'a> {
    let outer_res = &res_pair.result.result;
    let tx_result_code = map_transaction_result_code(outer_res.discriminant()).to_string();

    let mut has_inner_result = false;
    let mut inner_tx_result_code = None;
    let mut op_results: &'a [OperationResult] = &[];

    match outer_res {
        TransactionResultResult::TxFeeBumpInnerSuccess(inner_pair)
        | TransactionResultResult::TxFeeBumpInnerFailed(inner_pair) => {
            has_inner_result = true;
            let inner_res = &inner_pair.result.result;
            inner_tx_result_code =
                Some(map_transaction_result_code(inner_res.discriminant()).to_string());
            match inner_res {
                InnerTransactionResultResult::TxSuccess(results)
                | InnerTransactionResultResult::TxFailed(results) => {
                    op_results = results.as_slice();
                }
                _ => {}
            }
        }
        TransactionResultResult::TxSuccess(results)
        | TransactionResultResult::TxFailed(results) => {
            op_results = results.as_slice();
        }
        _ => {}
    }

    InspectedTxProcessing {
        res_pair,
        tx_meta,
        tx_result_code,
        has_inner_result,
        inner_tx_result_code,
        op_results,
    }
}

fn build_tx_processing_entries(
    lcm: &LedgerCloseMeta,
    observers: &mut OpProjectionObservers<'_>,
) -> Result<Vec<OperationTxProcessingEntry>, AdapterError> {
    let proc_len = tx_processing_len(lcm);
    if proc_len > MAX_PROJECTED_OPERATION_TXS {
        return Err(AdapterError::new(
            EXIT_DECODE_ERROR,
            "projection",
            "projection_limit_exceeded",
            format!(
                "tx_processing length {proc_len} exceeds MaxProjectedOperationTxs ({MAX_PROJECTED_OPERATION_TXS})"
            ),
            "success",
        ));
    }

    if let Some(cb) = observers.on_tx_processing_start.as_deref_mut() {
        cb();
    }

    // Pass 1 (bounded preflight): inspect entries and enforce MaxProjectedOperationsTotal
    // before mapping operation-result codes or allocating projected entries.
    let mut inspected_items = Vec::with_capacity(proc_len);
    let mut total_ops: usize = 0;

    match lcm {
        LedgerCloseMeta::V0(v0) => {
            for proc_item in v0.tx_processing.iter() {
                push_inspected_item(
                    &mut inspected_items,
                    &mut total_ops,
                    &proc_item.result,
                    &proc_item.tx_apply_processing,
                )?;
            }
        }
        LedgerCloseMeta::V1(v1) => {
            for proc_item in v1.tx_processing.iter() {
                push_inspected_item(
                    &mut inspected_items,
                    &mut total_ops,
                    &proc_item.result,
                    &proc_item.tx_apply_processing,
                )?;
            }
        }
        LedgerCloseMeta::V2(v2) => {
            for proc_item in v2.tx_processing.iter() {
                push_inspected_item(
                    &mut inspected_items,
                    &mut total_ops,
                    &proc_item.result,
                    &proc_item.tx_apply_processing,
                )?;
            }
        }
    }

    if let Some(cb) = observers.on_tx_result_mapping_start.as_deref_mut() {
        cb();
    }

    // Pass 2 (projection): construct projected entries only after preflight succeeds.
    let mut entries = Vec::with_capacity(inspected_items.len());
    for item in inspected_items {
        let mut op_result_codes = Vec::with_capacity(item.op_results.len());
        for op_res in item.op_results {
            op_result_codes.push(format_operation_result_entry(op_res));
        }
        let (tx_meta_version, op_meta_count) = extract_tx_meta_version_and_count(item.tx_meta)?;
        entries.push(OperationTxProcessingEntry {
            tx_hash: hex::encode(item.res_pair.transaction_hash.0),
            tx_result_code: item.tx_result_code,
            has_inner_result: item.has_inner_result,
            inner_tx_result_code: item.inner_tx_result_code,
            tx_meta_version,
            op_meta_count,
            op_result_codes,
        });
    }

    Ok(entries)
}

fn push_inspected_item<'a>(
    inspected_items: &mut Vec<InspectedTxProcessing<'a>>,
    total_ops: &mut usize,
    res_pair: &'a TransactionResultPair,
    tx_meta: &'a TransactionMeta,
) -> Result<(), AdapterError> {
    let item = inspect_tx_processing_item(res_pair, tx_meta);
    *total_ops = total_ops
        .checked_add(item.op_results.len())
        .ok_or_else(|| {
            AdapterError::new(
                EXIT_DECODE_ERROR,
                "projection",
                "projection_limit_exceeded",
                "cumulative op_result_codes count overflow",
                "success",
            )
        })?;
    if *total_ops > MAX_PROJECTED_OPERATIONS_TOTAL {
        return Err(AdapterError::new(
            EXIT_DECODE_ERROR,
            "projection",
            "projection_limit_exceeded",
            format!(
                "total op_result_codes count {} exceeds MaxProjectedOperationsTotal ({MAX_PROJECTED_OPERATIONS_TOTAL})",
                *total_ops
            ),
            "success",
        ));
    }
    inspected_items.push(item);
    Ok(())
}

fn extract_tx_meta_version_and_count(meta: &TransactionMeta) -> Result<(i32, u32), AdapterError> {
    let (version, len) = match meta {
        TransactionMeta::V0(ops) => (0_i32, ops.len()),
        TransactionMeta::V1(v1) => (1_i32, v1.operations.len()),
        TransactionMeta::V2(v2) => (2_i32, v2.operations.len()),
        TransactionMeta::V3(v3) => (3_i32, v3.operations.len()),
        TransactionMeta::V4(v4) => (4_i32, v4.operations.len()),
    };
    let count = u32::try_from(len).map_err(|_| {
        AdapterError::new(
            EXIT_DECODE_ERROR,
            "projection",
            "op_meta_count_overflow",
            "op_meta_count exceeds u32 range",
            "invalid_input",
        )
    })?;
    Ok((version, count))
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::decoder::decode_ledger_close_meta;
    use crate::op_enums::{
        map_operation_result_code_i32, map_operation_result_tr_type_i32, map_operation_type_i32,
        map_transaction_result_code_i32,
    };
    use crate::projection::build_semantic_projection;
    use crate::protocol::parse_and_validate_request;
    use stellar_xdr::{
        Asset, CreateAccountResult, ExtensionPoint, FeeBumpTransaction, FeeBumpTransactionEnvelope,
        FeeBumpTransactionExt, GeneralizedTransactionSet, Hash, InnerTransactionResult,
        InnerTransactionResultExt, InnerTransactionResultPair, InnerTransactionResultResult,
        LedgerCloseMetaExt, LedgerCloseMetaV0, LedgerCloseMetaV1, LedgerCloseMetaV2, LedgerHeader,
        LedgerHeaderExt, LedgerHeaderHistoryEntry, LedgerHeaderHistoryEntryExt, Limits, Memo,
        MuxedAccountMed25519, OperationBody, OperationMeta, OperationMetaV2, OperationResultTr,
        ParallelTxExecutionStage, ParallelTxsComponent, PaymentOp, PaymentResult, Preconditions,
        StellarValue, StellarValueExt, TimePoint, Transaction, TransactionEnvelope, TransactionExt,
        TransactionMeta, TransactionMetaV1, TransactionMetaV2, TransactionMetaV3,
        TransactionMetaV4, TransactionPhase, TransactionResult, TransactionResultExt,
        TransactionResultMeta, TransactionResultMetaV1, TransactionResultPair,
        TransactionResultResult, TransactionSet, TransactionSetV1, TransactionV0,
        TransactionV0Envelope, TransactionV0Ext, TransactionV1Envelope, TxSetComponent,
        TxSetComponentTxsMaybeDiscountedFee, Uint256, WriteXdr,
    };

    fn make_ed25519(b: u8) -> MuxedAccount {
        MuxedAccount::Ed25519(Uint256([b; 32]))
    }

    fn make_muxed(b: u8, id: u64) -> MuxedAccount {
        MuxedAccount::MuxedEd25519(MuxedAccountMed25519 {
            id,
            ed25519: Uint256([b; 32]),
        })
    }

    fn make_payment_op(source_account: Option<MuxedAccount>) -> Operation {
        Operation {
            source_account,
            body: OperationBody::Payment(PaymentOp {
                destination: make_ed25519(0x44),
                asset: Asset::Native,
                amount: 1000,
            }),
        }
    }

    fn make_tx_v0(ops: Vec<Operation>) -> TransactionEnvelope {
        TransactionEnvelope::TxV0(TransactionV0Envelope {
            tx: TransactionV0 {
                source_account_ed25519: Uint256([0x31; 32]),
                fee: 100,
                seq_num: stellar_xdr::SequenceNumber(1),
                time_bounds: None,
                memo: Memo::None,
                operations: ops.try_into().unwrap(),
                ext: TransactionV0Ext::V0,
            },
            signatures: Vec::new().try_into().unwrap(),
        })
    }

    fn make_tx_v1(ops: Vec<Operation>, muxed: bool) -> TransactionEnvelope {
        TransactionEnvelope::Tx(TransactionV1Envelope {
            tx: Transaction {
                source_account: if muxed {
                    make_muxed(0x33, 42)
                } else {
                    make_ed25519(0x33)
                },
                fee: 100,
                seq_num: stellar_xdr::SequenceNumber(1),
                cond: Preconditions::None,
                memo: Memo::None,
                operations: ops.try_into().unwrap(),
                ext: TransactionExt::V0,
            },
            signatures: Vec::new().try_into().unwrap(),
        })
    }

    fn make_fee_bump(
        ops: Vec<Operation>,
        muxed_fee: bool,
        muxed_inner: bool,
    ) -> TransactionEnvelope {
        TransactionEnvelope::TxFeeBump(FeeBumpTransactionEnvelope {
            tx: FeeBumpTransaction {
                fee_source: if muxed_fee {
                    make_muxed(0x51, 7)
                } else {
                    make_ed25519(0x51)
                },
                fee: 200,
                inner_tx: FeeBumpTransactionInnerTx::Tx(TransactionV1Envelope {
                    tx: Transaction {
                        source_account: if muxed_inner {
                            make_muxed(0x52, 8)
                        } else {
                            make_ed25519(0x52)
                        },
                        fee: 100,
                        seq_num: stellar_xdr::SequenceNumber(1),
                        cond: Preconditions::None,
                        memo: Memo::None,
                        operations: ops.try_into().unwrap(),
                        ext: TransactionExt::V0,
                    },
                    signatures: Vec::new().try_into().unwrap(),
                }),
                ext: FeeBumpTransactionExt::V0,
            },
            signatures: Vec::new().try_into().unwrap(),
        })
    }

    fn make_header(seq: u32, protocol: u32, close_time: u64) -> LedgerHeaderHistoryEntry {
        LedgerHeaderHistoryEntry {
            hash: Hash([0x11; 32]),
            header: LedgerHeader {
                ledger_version: protocol,
                previous_ledger_hash: Hash([0x22; 32]),
                scp_value: StellarValue {
                    tx_set_hash: Hash([0x00; 32]),
                    close_time: TimePoint(close_time),
                    upgrades: Vec::new().try_into().unwrap(),
                    ext: StellarValueExt::Basic,
                },
                tx_set_result_hash: Hash([0x00; 32]),
                bucket_list_hash: Hash([0x00; 32]),
                ledger_seq: seq,
                total_coins: 1000,
                fee_pool: 0,
                inflation_seq: 0,
                id_pool: 0,
                base_fee: 100,
                base_reserve: 5_000_000,
                max_tx_set_size: 100,
                skip_list: [Hash([0; 32]), Hash([0; 32]), Hash([0; 32]), Hash([0; 32])],
                ext: LedgerHeaderExt::V0,
            },
            ext: LedgerHeaderHistoryEntryExt::V0,
        }
    }

    fn make_res_pair(hash_byte: u8, result: TransactionResultResult) -> TransactionResultPair {
        TransactionResultPair {
            transaction_hash: Hash([hash_byte; 32]),
            result: TransactionResult {
                fee_charged: 100,
                result,
                ext: TransactionResultExt::V0,
            },
        }
    }

    fn make_op_meta_vec(count: usize) -> Vec<OperationMeta> {
        (0..count)
            .map(|_| OperationMeta {
                changes: Vec::new().try_into().unwrap(),
            })
            .collect()
    }

    fn make_tx_meta(version: i32, op_count: usize) -> TransactionMeta {
        let ops = make_op_meta_vec(op_count);
        match version {
            0 => TransactionMeta::V0(ops.try_into().unwrap()),
            1 => TransactionMeta::V1(TransactionMetaV1 {
                tx_changes: Vec::new().try_into().unwrap(),
                operations: ops.try_into().unwrap(),
            }),
            2 => TransactionMeta::V2(TransactionMetaV2 {
                tx_changes_before: Vec::new().try_into().unwrap(),
                operations: ops.try_into().unwrap(),
                tx_changes_after: Vec::new().try_into().unwrap(),
            }),
            3 => TransactionMeta::V3(TransactionMetaV3 {
                ext: ExtensionPoint::V0,
                tx_changes_before: Vec::new().try_into().unwrap(),
                operations: ops.try_into().unwrap(),
                tx_changes_after: Vec::new().try_into().unwrap(),
                soroban_meta: None,
            }),
            4 => {
                let ops_v2: Vec<OperationMetaV2> = (0..op_count)
                    .map(|_| OperationMetaV2 {
                        ext: ExtensionPoint::V0,
                        changes: Vec::new().try_into().unwrap(),
                        events: Vec::new().try_into().unwrap(),
                    })
                    .collect();
                TransactionMeta::V4(TransactionMetaV4 {
                    ext: ExtensionPoint::V0,
                    tx_changes_before: Vec::new().try_into().unwrap(),
                    operations: ops_v2.try_into().unwrap(),
                    tx_changes_after: Vec::new().try_into().unwrap(),
                    soroban_meta: None,
                    events: Vec::new().try_into().unwrap(),
                    diagnostic_events: Vec::new().try_into().unwrap(),
                })
            }
            _ => panic!("unsupported meta version {version}"),
        }
    }

    fn make_lcm_v0(
        envelopes: Vec<TransactionEnvelope>,
        procs: Vec<TransactionResultMeta>,
        seq: u32,
    ) -> LedgerCloseMeta {
        LedgerCloseMeta::V0(LedgerCloseMetaV0 {
            ledger_header: make_header(seq, 19, 1_700_000_000),
            tx_set: TransactionSet {
                previous_ledger_hash: Hash([0x22; 32]),
                txs: envelopes.try_into().unwrap(),
            },
            tx_processing: procs.try_into().unwrap(),
            upgrades_processing: Vec::new().try_into().unwrap(),
            scp_info: Vec::new().try_into().unwrap(),
        })
    }

    fn make_lcm_v1(
        phases: Vec<TransactionPhase>,
        procs: Vec<TransactionResultMeta>,
        seq: u32,
    ) -> LedgerCloseMeta {
        LedgerCloseMeta::V1(LedgerCloseMetaV1 {
            ext: LedgerCloseMetaExt::V0,
            ledger_header: make_header(seq, 20, 1_700_000_100),
            tx_set: GeneralizedTransactionSet::V1(TransactionSetV1 {
                previous_ledger_hash: Hash([0x22; 32]),
                phases: phases.try_into().unwrap(),
            }),
            tx_processing: procs.try_into().unwrap(),
            upgrades_processing: Vec::new().try_into().unwrap(),
            scp_info: Vec::new().try_into().unwrap(),
            total_byte_size_of_live_soroban_state: 0,
            evicted_keys: Vec::new().try_into().unwrap(),
            unused: Vec::new().try_into().unwrap(),
        })
    }

    fn make_lcm_v2(
        phases: Vec<TransactionPhase>,
        procs: Vec<TransactionResultMetaV1>,
        seq: u32,
    ) -> LedgerCloseMeta {
        LedgerCloseMeta::V2(LedgerCloseMetaV2 {
            ext: LedgerCloseMetaExt::V0,
            ledger_header: make_header(seq, 22, 1_700_000_200),
            tx_set: GeneralizedTransactionSet::V1(TransactionSetV1 {
                previous_ledger_hash: Hash([0x22; 32]),
                phases: phases.try_into().unwrap(),
            }),
            tx_processing: procs.try_into().unwrap(),
            upgrades_processing: Vec::new().try_into().unwrap(),
            scp_info: Vec::new().try_into().unwrap(),
            total_byte_size_of_live_soroban_state: 0,
            evicted_keys: Vec::new().try_into().unwrap(),
        })
    }

    #[test]
    fn exhaustive_enum_mappings_and_unknown_discriminants() {
        for v in 0..=26 {
            assert!(map_operation_type_i32(v).is_ok());
            assert!(map_operation_result_tr_type_i32(v).is_ok());
        }
        assert_eq!(
            map_operation_type_i32(27).unwrap_err().code,
            "unknown_operation_type"
        );
        assert_eq!(
            map_operation_result_tr_type_i32(27).unwrap_err().code,
            "unknown_op_result_tr"
        );

        for v in -6..=0 {
            assert!(map_operation_result_code_i32(v).is_ok());
        }
        assert_eq!(
            map_operation_result_code_i32(-7).unwrap_err().code,
            "unknown_op_result_code"
        );

        for v in -18..=1 {
            assert!(map_transaction_result_code_i32(v).is_ok());
        }
        assert_eq!(
            map_transaction_result_code_i32(2).unwrap_err().code,
            "unknown_tx_result_code"
        );

        assert_eq!(
            format_operation_result_entry(&OperationResult::OpBadAuth),
            "opBAD_AUTH"
        );
        assert_eq!(
            format_operation_result_entry(&OperationResult::OpInner(
                OperationResultTr::CreateAccount(CreateAccountResult::Success)
            )),
            "opINNER:CREATE_ACCOUNT_RESULT:0"
        );
        assert_eq!(
            format_operation_result_entry(&OperationResult::OpInner(OperationResultTr::Payment(
                PaymentResult::Underfunded
            ))),
            "opINNER:PAYMENT_RESULT:-2"
        );
    }

    #[test]
    fn projects_v0_v1_v2_fee_bump_muxed_and_meta_v0_to_v4() {
        let op_pay = OperationResult::OpInner(OperationResultTr::Payment(PaymentResult::Success));
        let op_bad = OperationResult::OpBadAuth;

        let lcm_v0 = make_lcm_v0(
            vec![
                make_tx_v0(vec![make_payment_op(Some(make_muxed(0x10, 9)))]),
                make_fee_bump(vec![make_payment_op(None)], true, true),
            ],
            vec![
                TransactionResultMeta {
                    result: make_res_pair(
                        0x01,
                        TransactionResultResult::TxSuccess(
                            vec![op_pay.clone()].try_into().unwrap(),
                        ),
                    ),
                    fee_processing: Vec::new().try_into().unwrap(),
                    tx_apply_processing: make_tx_meta(0, 1),
                },
                TransactionResultMeta {
                    result: make_res_pair(
                        0x02,
                        TransactionResultResult::TxFeeBumpInnerFailed(InnerTransactionResultPair {
                            transaction_hash: Hash([0x09; 32]),
                            result: InnerTransactionResult {
                                fee_charged: 50,
                                result: InnerTransactionResultResult::TxFailed(
                                    vec![op_bad].try_into().unwrap(),
                                ),
                                ext: InnerTransactionResultExt::V0,
                            },
                        }),
                    ),
                    fee_processing: Vec::new().try_into().unwrap(),
                    tx_apply_processing: make_tx_meta(1, 0),
                },
            ],
            100,
        );
        let raw_v0 = lcm_v0.to_xdr(Limits::none()).unwrap();
        let dec_v0 = decode_ledger_close_meta(&raw_v0).unwrap();
        let proj_v0 = build_operation_projection(&dec_v0).unwrap();
        assert_eq!(proj_v0.projection_version, "ops-1");
        assert_eq!(proj_v0.outer_variant, 0);
        assert_eq!(proj_v0.tx_set_summary.envelope_count, 2);
        assert_eq!(proj_v0.tx_set_summary.envelope_type_counts.tx_v0, 1);
        assert_eq!(proj_v0.tx_set_summary.envelope_type_counts.fee_bump, 1);
        assert_eq!(proj_v0.tx_set_summary.muxed_source_count, 3);
        assert_eq!(proj_v0.tx_processing.len(), 2);
        assert!(!proj_v0.tx_processing[0].has_inner_result);
        assert_eq!(proj_v0.tx_processing[0].inner_tx_result_code, None);
        assert_eq!(proj_v0.tx_processing[0].tx_meta_version, 0);
        assert_eq!(proj_v0.tx_processing[0].op_meta_count, 1);
        assert_eq!(
            proj_v0.tx_processing[0].op_result_codes,
            vec!["opINNER:PAYMENT_RESULT:0"]
        );
        assert!(proj_v0.tx_processing[1].has_inner_result);
        assert_eq!(
            proj_v0.tx_processing[1].inner_tx_result_code.as_deref(),
            Some("txFAILED")
        );
        assert_eq!(proj_v0.tx_processing[1].tx_meta_version, 1);
        assert_eq!(proj_v0.tx_processing[1].op_meta_count, 0);
        assert_eq!(proj_v0.tx_processing[1].op_result_codes, vec!["opBAD_AUTH"]);

        // V1 with GeneralizedTransactionSet V0 components + meta V2 & V3
        let lcm_v1 = make_lcm_v1(
            vec![TransactionPhase::V0(
                vec![TxSetComponent::TxsetCompTxsMaybeDiscountedFee(
                    TxSetComponentTxsMaybeDiscountedFee {
                        base_fee: None,
                        txs: vec![make_tx_v1(vec![make_payment_op(None)], true)]
                            .try_into()
                            .unwrap(),
                    },
                )]
                .try_into()
                .unwrap(),
            )],
            vec![TransactionResultMeta {
                result: make_res_pair(
                    0x03,
                    TransactionResultResult::TxSuccess(vec![op_pay].try_into().unwrap()),
                ),
                fee_processing: Vec::new().try_into().unwrap(),
                tx_apply_processing: make_tx_meta(3, 2),
            }],
            200,
        );
        let raw_v1 = lcm_v1.to_xdr(Limits::none()).unwrap();
        let proj_v1 =
            build_operation_projection(&decode_ledger_close_meta(&raw_v1).unwrap()).unwrap();
        assert_eq!(proj_v1.outer_variant, 1);
        assert_eq!(proj_v1.tx_processing[0].tx_meta_version, 3);
        assert_eq!(proj_v1.tx_processing[0].op_meta_count, 2);

        // V2 with ParallelTxsComponent + meta V4
        let lcm_v2 = make_lcm_v2(
            vec![TransactionPhase::V1(ParallelTxsComponent {
                base_fee: None,
                execution_stages: vec![ParallelTxExecutionStage(
                    vec![vec![make_tx_v1(vec![make_payment_op(None)], false)]
                        .try_into()
                        .unwrap()]
                    .try_into()
                    .unwrap(),
                )]
                .try_into()
                .unwrap(),
            })],
            vec![TransactionResultMetaV1 {
                ext: ExtensionPoint::V0,
                result: make_res_pair(0x04, TransactionResultResult::TxBadSeq),
                fee_processing: Vec::new().try_into().unwrap(),
                tx_apply_processing: make_tx_meta(4, 0),
                post_tx_apply_fee_processing: Vec::new().try_into().unwrap(),
            }],
            300,
        );
        let raw_v2 = lcm_v2.to_xdr(Limits::none()).unwrap();
        let proj_v2 =
            build_operation_projection(&decode_ledger_close_meta(&raw_v2).unwrap()).unwrap();
        assert_eq!(proj_v2.outer_variant, 2);
        assert_eq!(proj_v2.tx_processing[0].tx_result_code, "txBAD_SEQ");
        assert_eq!(proj_v2.tx_processing[0].tx_meta_version, 4);
        assert!(proj_v2.tx_processing[0].op_result_codes.is_empty());

        // Ensure LedgerSemanticProjection v1 remains unchanged on V0
        let v1_proj = build_semantic_projection(&dec_v0).unwrap();
        assert_eq!(v1_proj.projection_version, "1");
        assert_eq!(v1_proj.transactions.total, 2);
        assert_eq!(v1_proj.transactions.successful, 1);
    }

    #[test]
    fn enforces_32_33_tx_and_200_201_op_preflight_and_24kib_bounds() {
        let op_success =
            OperationResult::OpInner(OperationResultTr::Payment(PaymentResult::Success));

        // 32 txs accepted
        let envs32: Vec<_> = (0..32).map(|_| make_tx_v1(vec![], false)).collect();
        let procs32: Vec<_> = (0..32)
            .map(|i| TransactionResultMeta {
                result: make_res_pair(
                    i as u8,
                    TransactionResultResult::TxSuccess(Vec::new().try_into().unwrap()),
                ),
                fee_processing: Vec::new().try_into().unwrap(),
                tx_apply_processing: make_tx_meta(0, 0),
            })
            .collect();
        let lcm32 = make_lcm_v0(envs32.clone(), procs32.clone(), 400);
        let proj32 = build_operation_projection(&lcm32).unwrap();
        assert_eq!(proj32.tx_set_summary.envelope_count, 32);
        assert_eq!(proj32.tx_processing.len(), 32);

        // More than 32 envelopes (40) with 32 tx_processing entries across V0, V1, and V2: accepted & full envelope count preserved
        let envs40: Vec<_> = (0..40).map(|_| make_tx_v1(vec![], false)).collect();
        let lcm40_v0 = make_lcm_v0(envs40.clone(), procs32.clone(), 400);
        let proj40_v0 = build_operation_projection(&lcm40_v0).unwrap();
        assert_eq!(proj40_v0.tx_set_summary.envelope_count, 40);
        assert_eq!(proj40_v0.tx_set_summary.envelope_type_counts.tx, 40);
        assert_eq!(proj40_v0.tx_processing.len(), 32);

        let lcm40_v1 = make_lcm_v1(
            vec![TransactionPhase::V0(
                vec![TxSetComponent::TxsetCompTxsMaybeDiscountedFee(
                    TxSetComponentTxsMaybeDiscountedFee {
                        base_fee: None,
                        txs: envs40.clone().try_into().unwrap(),
                    },
                )]
                .try_into()
                .unwrap(),
            )],
            procs32.clone(),
            401,
        );
        let proj40_v1 = build_operation_projection(&lcm40_v1).unwrap();
        assert_eq!(proj40_v1.tx_set_summary.envelope_count, 40);
        assert_eq!(proj40_v1.tx_set_summary.envelope_type_counts.tx, 40);
        assert_eq!(proj40_v1.tx_processing.len(), 32);

        let procs32_v2: Vec<_> = (0..32)
            .map(|i| TransactionResultMetaV1 {
                ext: ExtensionPoint::V0,
                result: make_res_pair(
                    i as u8,
                    TransactionResultResult::TxSuccess(Vec::new().try_into().unwrap()),
                ),
                fee_processing: Vec::new().try_into().unwrap(),
                tx_apply_processing: make_tx_meta(4, 0),
                post_tx_apply_fee_processing: Vec::new().try_into().unwrap(),
            })
            .collect();
        let lcm40_v2 = make_lcm_v2(
            vec![TransactionPhase::V1(ParallelTxsComponent {
                base_fee: None,
                execution_stages: vec![ParallelTxExecutionStage(
                    vec![envs40.try_into().unwrap()].try_into().unwrap(),
                )]
                .try_into()
                .unwrap(),
            })],
            procs32_v2,
            402,
        );
        let proj40_v2 = build_operation_projection(&lcm40_v2).unwrap();
        assert_eq!(proj40_v2.tx_set_summary.envelope_count, 40);
        assert_eq!(proj40_v2.tx_set_summary.envelope_type_counts.tx, 40);
        assert_eq!(proj40_v2.tx_processing.len(), 32);

        // 33 processing entries: summary runs, but tx_processing rejects BEFORE on_tx_processing_start
        let mut envs33 = envs32.clone();
        envs33.push(make_tx_v1(vec![], false));
        let mut procs33 = procs32.clone();
        procs33.push(TransactionResultMeta {
            result: make_res_pair(
                33,
                TransactionResultResult::TxSuccess(Vec::new().try_into().unwrap()),
            ),
            fee_processing: Vec::new().try_into().unwrap(),
            tx_apply_processing: make_tx_meta(0, 0),
        });
        let lcm33 = make_lcm_v0(envs33, procs33.clone(), 401);
        let mut summary_called = false;
        let mut proc_called = false;
        let err = build_operation_projection_with_observers(
            &lcm33,
            &mut OpProjectionObservers {
                on_summary_start: Some(&mut || summary_called = true),
                on_tx_processing_start: Some(&mut || proc_called = true),
                ..Default::default()
            },
        )
        .unwrap_err();
        assert_eq!(err.code, "projection_limit_exceeded");
        assert!(summary_called);
        assert!(!proc_called);

        // 32 envelopes in tx_set, 33 entries in tx_processing rejected before on_tx_processing_start
        let lcm33_proc = make_lcm_v0(envs32, procs33, 402);
        let mut proc_called_2 = false;
        let err2 = build_operation_projection_with_observers(
            &lcm33_proc,
            &mut OpProjectionObservers {
                on_tx_processing_start: Some(&mut || proc_called_2 = true),
                ..Default::default()
            },
        )
        .unwrap_err();
        assert_eq!(err2.code, "projection_limit_exceeded");
        assert!(!proc_called_2);

        // 200 ops (19*10 ordinary + 1 txBAD_SEQ (0 ops) + 1 fee-bump inner 10 ops) accepted
        let envs19: Vec<_> = (0..19)
            .map(|_| make_tx_v1(vec![make_payment_op(None); 10], false))
            .collect();
        let procs19: Vec<_> = (0..19)
            .map(|i| TransactionResultMeta {
                result: make_res_pair(
                    i as u8,
                    TransactionResultResult::TxSuccess(
                        vec![op_success.clone(); 10].try_into().unwrap(),
                    ),
                ),
                fee_processing: Vec::new().try_into().unwrap(),
                tx_apply_processing: make_tx_meta(0, 10),
            })
            .collect();

        let make_fb_inner = |ops: Vec<OperationResult>| {
            TransactionResultResult::TxFeeBumpInnerSuccess(InnerTransactionResultPair {
                transaction_hash: Hash([0xaa; 32]),
                result: InnerTransactionResult {
                    fee_charged: 50,
                    result: InnerTransactionResultResult::TxSuccess(ops.try_into().unwrap()),
                    ext: InnerTransactionResultExt::V0,
                },
            })
        };

        let mut envs_200 = envs19.clone();
        envs_200.push(make_tx_v1(vec![], false));
        envs_200.push(make_fee_bump(vec![make_payment_op(None); 10], false, false));
        let mut procs_200 = procs19.clone();
        procs_200.push(TransactionResultMeta {
            result: make_res_pair(19, TransactionResultResult::TxBadSeq),
            fee_processing: Vec::new().try_into().unwrap(),
            tx_apply_processing: make_tx_meta(0, 0),
        });
        procs_200.push(TransactionResultMeta {
            result: make_res_pair(20, make_fb_inner(vec![op_success.clone(); 10])),
            fee_processing: Vec::new().try_into().unwrap(),
            tx_apply_processing: make_tx_meta(0, 10),
        });

        let lcm_200 = make_lcm_v0(envs_200, procs_200, 403);
        let mut mapping_started_200 = false;
        let proj_200 = build_operation_projection_with_observers(
            &lcm_200,
            &mut OpProjectionObservers {
                on_tx_result_mapping_start: Some(&mut || mapping_started_200 = true),
                ..Default::default()
            },
        )
        .unwrap();
        assert!(mapping_started_200);
        let total_ops: usize = proj_200
            .tx_processing
            .iter()
            .map(|e| e.op_result_codes.len())
            .sum();
        assert_eq!(total_ops, 200);

        // 201 ops via fee-bump inner rejected during preflight before mapping
        let mut envs_201 = envs19;
        envs_201.push(make_tx_v1(vec![], false));
        envs_201.push(make_fee_bump(vec![make_payment_op(None); 11], false, false));
        let mut procs_201 = procs19;
        procs_201.push(TransactionResultMeta {
            result: make_res_pair(19, TransactionResultResult::TxBadSeq),
            fee_processing: Vec::new().try_into().unwrap(),
            tx_apply_processing: make_tx_meta(0, 0),
        });
        procs_201.push(TransactionResultMeta {
            result: make_res_pair(20, make_fb_inner(vec![op_success; 11])),
            fee_processing: Vec::new().try_into().unwrap(),
            tx_apply_processing: make_tx_meta(0, 11),
        });
        let lcm_201 = make_lcm_v0(envs_201, procs_201, 404);
        let mut mapping_started_201 = false;
        let err_201 = build_operation_projection_with_observers(
            &lcm_201,
            &mut OpProjectionObservers {
                on_tx_result_mapping_start: Some(&mut || mapping_started_201 = true),
                ..Default::default()
            },
        )
        .unwrap_err();
        assert_eq!(err_201.code, "projection_limit_exceeded");
        assert!(!mapping_started_201);

        // MaxOperationProjectionBytes check
        let serialized_len = serde_json::to_vec(&proj_200).unwrap().len();
        let err_bytes = build_operation_projection_with_observers(
            &lcm_200,
            &mut OpProjectionObservers {
                max_bytes_override: Some(serialized_len - 1),
                ..Default::default()
            },
        )
        .unwrap_err();
        assert_eq!(err_bytes.code, "projection_limit_exceeded");
        let exact_ok = build_operation_projection_with_observers(
            &lcm_200,
            &mut OpProjectionObservers {
                max_bytes_override: Some(serialized_len),
                ..Default::default()
            },
        )
        .unwrap();
        assert_eq!(exact_ok.projection_version, "ops-1");
        assert_eq!(MAX_OPERATION_PROJECTION_BYTES, 24576);
    }

    #[test]
    fn protocol_dispatch_accepts_decode_ledger_operations() {
        let req_json = serde_json::json!({
            "schema_version": "1",
            "run_id": "run-ops1",
            "case_id": "case-ops1",
            "operation": "decode_ledger_operations",
            "input_path": "/tmp/ledger.xdr",
            "input_format": "LedgerCloseMeta",
            "input_sha256": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
            "target": {
                "adapter_id": "rust-xdr",
                "adapter_version": "0.1.0",
                "sdk_version": "30.0.0"
            },
            "limits": {
                "timeout_ms": 5000,
                "max_input_bytes": 1048576,
                "max_output_bytes": 1048576
            }
        });
        let parsed = parse_and_validate_request(&req_json.to_string()).unwrap();
        assert_eq!(parsed.operation, "decode_ledger_operations");
    }
}
