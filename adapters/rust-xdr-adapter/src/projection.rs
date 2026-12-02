use crate::decoder::{is_tx_result_success, tx_result_pair_v0_v1, tx_result_pair_v2};
use crate::protocol::{AdapterError, EXIT_DECODE_ERROR};
use serde::Serialize;
use stellar_xdr::{LedgerCloseMeta, LedgerHeaderHistoryEntry, TransactionResultPair};

pub const PROJECTION_VERSION: &str = "1";
pub const MAX_PROJECTED_HASHES: usize = 256;

#[derive(Debug, Clone, Serialize, PartialEq, Eq)]
pub struct LedgerProjection {
    pub sequence: u32,
    pub protocol_version: u32,
    pub close_time_unix: i64,
    pub ledger_hash: String,
    pub previous_ledger_hash: String,
}

#[derive(Debug, Clone, Serialize, PartialEq, Eq)]
pub struct TransactionsProjection {
    pub total: u32,
    pub successful: u32,
    pub failed: u32,
    pub hashes: Vec<String>,
    pub hashes_truncated: bool,
}

#[derive(Debug, Clone, Serialize, PartialEq, Eq)]
pub struct SemanticProjection {
    pub projection_version: String,
    pub xdr_type: String,
    pub outer_variant: u32,
    pub ledger: LedgerProjection,
    pub transactions: TransactionsProjection,
}

pub fn build_semantic_projection(
    lcm: &LedgerCloseMeta,
) -> Result<SemanticProjection, AdapterError> {
    let (outer_variant, header_entry, pairs): (
        u32,
        &LedgerHeaderHistoryEntry,
        Vec<&TransactionResultPair>,
    ) = match lcm {
        LedgerCloseMeta::V0(v0) => (
            0,
            &v0.ledger_header,
            v0.tx_processing.iter().map(tx_result_pair_v0_v1).collect(),
        ),
        LedgerCloseMeta::V1(v1) => (
            1,
            &v1.ledger_header,
            v1.tx_processing.iter().map(tx_result_pair_v0_v1).collect(),
        ),
        LedgerCloseMeta::V2(v2) => (
            2,
            &v2.ledger_header,
            v2.tx_processing.iter().map(tx_result_pair_v2).collect(),
        ),
    };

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

    let total_usize = pairs.len();
    let total = u32::try_from(total_usize).map_err(|_| {
        AdapterError::new(
            EXIT_DECODE_ERROR,
            "projection",
            "tx_count_overflow",
            "transaction count exceeds u32 range",
            "invalid_input",
        )
    })?;

    let mut successful: u32 = 0;
    let mut failed: u32 = 0;
    let mut hashes = Vec::with_capacity(total_usize.min(MAX_PROJECTED_HASHES));
    let hashes_truncated = total_usize > MAX_PROJECTED_HASHES;

    for (idx, pair) in pairs.iter().enumerate() {
        if is_tx_result_success(pair) {
            successful += 1;
        } else {
            failed += 1;
        }
        if idx < MAX_PROJECTED_HASHES {
            hashes.push(hex::encode(pair.transaction_hash.0));
        }
    }

    Ok(SemanticProjection {
        projection_version: PROJECTION_VERSION.to_string(),
        xdr_type: "LedgerCloseMeta".to_string(),
        outer_variant,
        ledger: LedgerProjection {
            sequence: header_entry.header.ledger_seq,
            protocol_version: header_entry.header.ledger_version,
            close_time_unix,
            ledger_hash: hex::encode(header_entry.hash.0),
            previous_ledger_hash: hex::encode(header_entry.header.previous_ledger_hash.0),
        },
        transactions: TransactionsProjection {
            total,
            successful,
            failed,
            hashes,
            hashes_truncated,
        },
    })
}
