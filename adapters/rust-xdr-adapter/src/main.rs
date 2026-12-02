use stellar_xdr::LedgerCloseMeta;

fn main() {
    let _ = std::any::type_name::<LedgerCloseMeta>();
    println!("stellar-xdr 30.0.0 minimal decoder proof ready");
}

#[cfg(test)]
mod tests {
    use super::*;
    use stellar_xdr::{
        Hash, LedgerCloseMetaV0, LedgerHeader, LedgerHeaderHistoryEntry, Limits, ReadXdr,
        StellarValue, TimePoint, TransactionSet, WriteXdr,
    };

    fn sample_v0_bytes() -> Vec<u8> {
        let lcm = LedgerCloseMeta::V0(LedgerCloseMetaV0 {
            ledger_header: LedgerHeaderHistoryEntry {
                hash: Hash([0x11; 32]),
                header: LedgerHeader {
                    ledger_version: 21,
                    previous_ledger_hash: Hash([0x00; 32]),
                    scp_value: StellarValue {
                        tx_set_hash: Hash([0x00; 32]),
                        close_time: TimePoint(1700000000),
                        upgrades: Vec::new().try_into().unwrap(),
                        ext: stellar_xdr::StellarValueExt::Basic,
                    },
                    tx_set_result_hash: Hash([0x00; 32]),
                    bucket_list_hash: Hash([0x00; 32]),
                    ledger_seq: 100,
                    total_coins: 0,
                    fee_pool: 0,
                    inflation_seq: 0,
                    id_pool: 0,
                    base_fee: 100,
                    base_reserve: 5000000,
                    max_tx_set_size: 100,
                    skip_list: [Hash([0; 32]), Hash([0; 32]), Hash([0; 32]), Hash([0; 32])],
                    ext: stellar_xdr::LedgerHeaderExt::V0,
                },
                ext: stellar_xdr::LedgerHeaderHistoryEntryExt::V0,
            },
            tx_set: TransactionSet {
                previous_ledger_hash: Hash([0x00; 32]),
                txs: Vec::new().try_into().unwrap(),
            },
            tx_processing: Vec::new().try_into().unwrap(),
            upgrades_processing: Vec::new().try_into().unwrap(),
            scp_info: Vec::new().try_into().unwrap(),
        });
        lcm.to_xdr(Limits::none()).unwrap()
    }

    #[test]
    fn proves_v0_v1_v2_types_and_limits_and_trailing_rejection() {
        let bytes = sample_v0_bytes();
        let limits = Limits {
            depth: 500,
            len: bytes.len(),
        };
        let decoded = LedgerCloseMeta::from_xdr(&bytes, limits.clone()).expect("valid V0 XDR");
        match decoded {
            LedgerCloseMeta::V0(_) | LedgerCloseMeta::V1(_) | LedgerCloseMeta::V2(_) => {}
        }

        // Trailing byte must be rejected by from_xdr.
        let mut trailing = bytes.clone();
        trailing.push(0x00);
        let trailing_limits = Limits {
            depth: 500,
            len: trailing.len(),
        };
        assert!(
            LedgerCloseMeta::from_xdr(&trailing, trailing_limits).is_err(),
            "from_xdr must reject trailing XDR bytes"
        );

        // Explicit byte limit must reject larger input.
        let tight_limits = Limits {
            depth: 500,
            len: bytes.len() - 1,
        };
        assert!(
            LedgerCloseMeta::from_xdr(&bytes, tight_limits).is_err(),
            "from_xdr must enforce Limits::len"
        );
    }
}
