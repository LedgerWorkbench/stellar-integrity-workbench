mod decoder;
mod op_enums;
mod op_projection;
mod projection;
mod protocol;

use std::io::Write;
use std::time::Instant;

use decoder::decode_ledger_close_meta;
use op_projection::build_operation_projection;
use projection::build_semantic_projection;
use protocol::{
    build_error_result, build_success_result, load_and_verify_input, parse_and_validate_request,
    read_bounded_stdin, AdapterError, AdapterRequest, ADAPTER_ID, ADAPTER_VERSION, EXIT_OK,
    EXIT_PROTOCOL_ERROR, EXIT_USAGE_ERROR, MAX_REQUEST_BYTES, SDK_VERSION, SUPPORTED_OPERATION_OPS,
};

fn elapsed_ms(start: Instant) -> u64 {
    u64::try_from(start.elapsed().as_millis()).unwrap_or(u64::MAX)
}

fn write_result_stdout(json_str: &str) {
    let mut stdout = std::io::stdout().lock();
    let _ = stdout.write_all(json_str.as_bytes());
    let _ = stdout.write_all(b"\n");
    let _ = stdout.flush();
}

fn run() -> i32 {
    let args: Vec<String> = std::env::args().collect();
    if args.len() == 2 && (args[1] == "version" || args[1] == "--version") {
        println!("{ADAPTER_ID} {ADAPTER_VERSION} (stellar-xdr {SDK_VERSION})");
        return EXIT_OK;
    }
    if args.len() == 2 && (args[1] == "help" || args[1] == "--help" || args[1] == "-h") {
        println!("Usage: {ADAPTER_ID}-adapter [version|help]\nReads one Protocol v1 JSON request from stdin and writes one JSON result to stdout.");
        return EXIT_OK;
    }
    if args.len() > 1 {
        eprintln!("error: unexpected CLI arguments");
        return EXIT_USAGE_ERROR;
    }

    let start = Instant::now();
    let mut parsed_req: Option<AdapterRequest> = None;
    let mut verified_sha: Option<String> = None;

    let outcome: Result<(AdapterRequest, String, serde_json::Value), AdapterError> = (|| {
        let raw_req = read_bounded_stdin(MAX_REQUEST_BYTES)?;
        let req = parse_and_validate_request(&raw_req)?;
        parsed_req = Some(req.clone());

        let (raw_xdr, sha_hex) = load_and_verify_input(
            &req.input_path,
            &req.input_sha256,
            req.limits.max_input_bytes,
        )?;
        verified_sha = Some(sha_hex.clone());

        let lcm = decode_ledger_close_meta(&raw_xdr)?;
        let proj_val = if req.operation == SUPPORTED_OPERATION_OPS {
            let proj = build_operation_projection(&lcm)?;
            serde_json::to_value(&proj)
        } else {
            let proj = build_semantic_projection(&lcm)?;
            serde_json::to_value(&proj)
        }
        .map_err(|e| {
            AdapterError::new(
                EXIT_PROTOCOL_ERROR,
                "projection",
                "projection_serialize_failed",
                format!("failed to serialize semantic projection: {e}"),
                "success",
            )
        })?;
        Ok((req, sha_hex, proj_val))
    })();

    match outcome {
        Ok((req, sha_hex, proj_val)) => {
            let max_out = req.limits.max_output_bytes as usize;
            let res = build_success_result(&req, sha_hex, elapsed_ms(start), proj_val);
            match serde_json::to_string(&res) {
                Ok(serialized) if serialized.len() + 1 <= max_out => {
                    write_result_stdout(&serialized);
                    EXIT_OK
                }
                _ => {
                    let err = AdapterError::new(
                        EXIT_PROTOCOL_ERROR,
                        "protocol",
                        "output_too_large",
                        "serialized adapter response exceeds limits.max_output_bytes",
                        "success",
                    );
                    let err_res =
                        build_error_result(Some(&req), verified_sha, elapsed_ms(start), &err);
                    if let Ok(s) = serde_json::to_string(&err_res) {
                        write_result_stdout(&s);
                    }
                    err.exit_code
                }
            }
        }
        Err(err) => {
            let err_res =
                build_error_result(parsed_req.as_ref(), verified_sha, elapsed_ms(start), &err);
            if let Ok(s) = serde_json::to_string(&err_res) {
                write_result_stdout(&s);
            }
            err.exit_code
        }
    }
}

fn main() {
    std::process::exit(run());
}

#[cfg(test)]
mod tests {
    use super::*;
    use stellar_xdr::{
        GeneralizedTransactionSet, Hash, InnerTransactionResult, InnerTransactionResultPair,
        InnerTransactionResultResult, LedgerCloseMeta, LedgerCloseMetaV0, LedgerCloseMetaV1,
        LedgerCloseMetaV2, LedgerHeader, LedgerHeaderExt, LedgerHeaderHistoryEntry,
        LedgerHeaderHistoryEntryExt, OperationResult, ParallelTxExecutionStage,
        ParallelTxsComponent, StellarValue, StellarValueExt, TimePoint, TransactionEnvelope,
        TransactionMeta, TransactionPhase, TransactionResult, TransactionResultMeta,
        TransactionResultMetaV1, TransactionResultPair, TransactionResultResult, TransactionSet,
        TransactionSetV1, TxSetComponent, TxSetComponentTxsMaybeDiscountedFee, WriteXdr,
    };

    fn make_header(seq: u32, protocol: u32, close_time: u64) -> LedgerHeaderHistoryEntry {
        LedgerHeaderHistoryEntry {
            hash: Hash([0x11; 32]),
            header: LedgerHeader {
                ledger_version: protocol,
                previous_ledger_hash: Hash([0x08; 32]),
                scp_value: StellarValue {
                    tx_set_hash: Hash([0x00; 32]),
                    close_time: TimePoint(close_time),
                    upgrades: Vec::new().try_into().unwrap(),
                    ext: StellarValueExt::Basic,
                },
                tx_set_result_hash: Hash([0x00; 32]),
                bucket_list_hash: Hash([0x00; 32]),
                ledger_seq: seq,
                total_coins: 0,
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

    fn make_tx_env() -> TransactionEnvelope {
        TransactionEnvelope::Tx(stellar_xdr::TransactionV1Envelope {
            tx: stellar_xdr::Transaction {
                source_account: stellar_xdr::MuxedAccount::Ed25519(stellar_xdr::Uint256(
                    [0x33; 32],
                )),
                fee: 100,
                seq_num: stellar_xdr::SequenceNumber(1),
                cond: stellar_xdr::Preconditions::None,
                memo: stellar_xdr::Memo::None,
                operations: Vec::new().try_into().unwrap(),
                ext: stellar_xdr::TransactionExt::V0,
            },
            signatures: Vec::new().try_into().unwrap(),
        })
    }

    fn make_tx_pair(idx: usize, kind: u8) -> TransactionResultPair {
        let mut hash_bytes = [0u8; 32];
        hash_bytes[0] = (idx >> 8) as u8;
        hash_bytes[1] = idx as u8;
        hash_bytes[31] = 0xaa;
        let result = match kind {
            0 => TransactionResultResult::TxSuccess(
                Vec::<OperationResult>::new().try_into().unwrap(),
            ),
            1 => TransactionResultResult::TxFeeBumpInnerSuccess(InnerTransactionResultPair {
                transaction_hash: Hash(hash_bytes),
                result: InnerTransactionResult {
                    fee_charged: 100,
                    result: InnerTransactionResultResult::TxSuccess(
                        Vec::<OperationResult>::new().try_into().unwrap(),
                    ),
                    ext: stellar_xdr::InnerTransactionResultExt::V0,
                },
            }),
            _ => {
                TransactionResultResult::TxFailed(Vec::<OperationResult>::new().try_into().unwrap())
            }
        };
        TransactionResultPair {
            transaction_hash: Hash(hash_bytes),
            result: TransactionResult {
                fee_charged: 100,
                result,
                ext: stellar_xdr::TransactionResultExt::V0,
            },
        }
    }

    #[test]
    fn decodes_v0_v1_v2_and_truncates_at_256() {
        // V0
        let v0 = LedgerCloseMeta::V0(LedgerCloseMetaV0 {
            ledger_header: make_header(100, 21, 1700000100),
            tx_set: TransactionSet {
                previous_ledger_hash: Hash([0x08; 32]),
                txs: vec![make_tx_env()].try_into().unwrap(),
            },
            tx_processing: vec![TransactionResultMeta {
                result: make_tx_pair(0, 0),
                fee_processing: Vec::new().try_into().unwrap(),
                tx_apply_processing: TransactionMeta::V0(Vec::new().try_into().unwrap()),
            }]
            .try_into()
            .unwrap(),
            upgrades_processing: Vec::new().try_into().unwrap(),
            scp_info: Vec::new().try_into().unwrap(),
        });
        let v0_bytes = v0.to_xdr(stellar_xdr::Limits::none()).unwrap();
        let p0 = build_semantic_projection(&decode_ledger_close_meta(&v0_bytes).unwrap()).unwrap();
        assert_eq!(p0.outer_variant, 0);
        assert_eq!(p0.transactions.total, 1);
        assert_eq!(p0.transactions.successful, 1);
        assert_eq!(p0.transactions.failed, 0);

        // V1 with 257 transactions (including fee bump inner success & failed)
        let mut envs = Vec::with_capacity(257);
        let mut metas = Vec::with_capacity(257);
        for i in 0..257 {
            envs.push(make_tx_env());
            let kind = if i == 1 {
                1
            } else if i == 2 {
                2
            } else {
                0
            };
            metas.push(TransactionResultMeta {
                result: make_tx_pair(i, kind),
                fee_processing: Vec::new().try_into().unwrap(),
                tx_apply_processing: TransactionMeta::V0(Vec::new().try_into().unwrap()),
            });
        }
        let v1 = LedgerCloseMeta::V1(LedgerCloseMetaV1 {
            ext: stellar_xdr::LedgerCloseMetaExt::V0,
            ledger_header: make_header(205, 22, 1700000200),
            tx_set: GeneralizedTransactionSet::V1(TransactionSetV1 {
                previous_ledger_hash: Hash([0x08; 32]),
                phases: vec![TransactionPhase::V0(
                    vec![TxSetComponent::TxsetCompTxsMaybeDiscountedFee(
                        TxSetComponentTxsMaybeDiscountedFee {
                            base_fee: None,
                            txs: envs.try_into().unwrap(),
                        },
                    )]
                    .try_into()
                    .unwrap(),
                )]
                .try_into()
                .unwrap(),
            }),
            tx_processing: metas.try_into().unwrap(),
            upgrades_processing: Vec::new().try_into().unwrap(),
            scp_info: Vec::new().try_into().unwrap(),
            total_byte_size_of_live_soroban_state: 0,
            evicted_keys: Vec::new().try_into().unwrap(),
            unused: Vec::new().try_into().unwrap(),
        });
        let v1_bytes = v1.to_xdr(stellar_xdr::Limits::none()).unwrap();
        let p1 = build_semantic_projection(&decode_ledger_close_meta(&v1_bytes).unwrap()).unwrap();
        assert_eq!(p1.outer_variant, 1);
        assert_eq!(p1.transactions.total, 257);
        assert_eq!(p1.transactions.successful, 256);
        assert_eq!(p1.transactions.failed, 1);
        assert!(p1.transactions.hashes_truncated);
        assert_eq!(p1.transactions.hashes.len(), 256);

        // V2 parallel phase
        let stage1: ParallelTxExecutionStage = vec![stellar_xdr::DependentTxCluster(
            vec![make_tx_env()].try_into().unwrap(),
        )]
        .try_into()
        .unwrap();
        let stage2: ParallelTxExecutionStage = vec![stellar_xdr::DependentTxCluster(
            vec![make_tx_env()].try_into().unwrap(),
        )]
        .try_into()
        .unwrap();
        let v2 = LedgerCloseMeta::V2(LedgerCloseMetaV2 {
            ext: stellar_xdr::LedgerCloseMetaExt::V0,
            ledger_header: make_header(300, 23, 1700000300),
            tx_set: GeneralizedTransactionSet::V1(TransactionSetV1 {
                previous_ledger_hash: Hash([0x08; 32]),
                phases: vec![TransactionPhase::V1(ParallelTxsComponent {
                    base_fee: None,
                    execution_stages: vec![stage1, stage2].try_into().unwrap(),
                })]
                .try_into()
                .unwrap(),
            }),
            tx_processing: vec![
                TransactionResultMetaV1 {
                    ext: stellar_xdr::ExtensionPoint::V0,
                    result: make_tx_pair(0, 0),
                    fee_processing: Vec::new().try_into().unwrap(),
                    tx_apply_processing: TransactionMeta::V0(Vec::new().try_into().unwrap()),
                    post_tx_apply_fee_processing: Vec::new().try_into().unwrap(),
                },
                TransactionResultMetaV1 {
                    ext: stellar_xdr::ExtensionPoint::V0,
                    result: make_tx_pair(1, 2),
                    fee_processing: Vec::new().try_into().unwrap(),
                    tx_apply_processing: TransactionMeta::V0(Vec::new().try_into().unwrap()),
                    post_tx_apply_fee_processing: Vec::new().try_into().unwrap(),
                },
            ]
            .try_into()
            .unwrap(),
            upgrades_processing: Vec::new().try_into().unwrap(),
            scp_info: Vec::new().try_into().unwrap(),
            total_byte_size_of_live_soroban_state: 0,
            evicted_keys: Vec::new().try_into().unwrap(),
        });
        let v2_bytes = v2.to_xdr(stellar_xdr::Limits::none()).unwrap();
        let p2 = build_semantic_projection(&decode_ledger_close_meta(&v2_bytes).unwrap()).unwrap();
        assert_eq!(p2.outer_variant, 2);
        assert_eq!(p2.transactions.total, 2);
        assert_eq!(p2.transactions.successful, 1);
        assert_eq!(p2.transactions.failed, 1);
        assert!(!p2.transactions.hashes_truncated);
    }

    #[test]
    fn rejects_empty_truncated_trailing_and_unsupported_variant() {
        assert_eq!(
            decode_ledger_close_meta(&[]).unwrap_err().code,
            "xdr_truncated_discriminant"
        );
        assert_eq!(
            decode_ledger_close_meta(&[0, 0, 0, 9])
                .unwrap_err()
                .decode_status,
            "unsupported_type"
        );
        assert_eq!(
            decode_ledger_close_meta(&[0, 0, 0, 1, 0xff])
                .unwrap_err()
                .code,
            "xdr_decode_failed"
        );
    }
}
