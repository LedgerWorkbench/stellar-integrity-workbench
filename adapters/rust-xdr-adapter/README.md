# Rust XDR Adapter (`rust-xdr`)

Implements Adapter Process Protocol v1 for Stellar Integrity Workbench using Stellar's official Rust XDR library.

## Runtime and Pinned Dependencies

- **Rust Toolchain:** Stable `rustc 1.97.1` / `cargo 1.97.1` (`stellar-xdr` `30.0.0` declares `rust-version = "1.87.0"`)
- **Pinned SDK:** `stellar-xdr = "=30.0.0"` (locked in `Cargo.lock`)

## Verified `stellar-xdr` `30.0.0` APIs

- `LedgerCloseMeta::from_xdr(raw_bytes, Limits { depth: 500, len: raw_bytes.len() })` — enforces explicit byte-length and recursion-depth limits and rejects trailing XDR bytes.
- Outer variants `LedgerCloseMeta::V0`, `LedgerCloseMeta::V1`, and `LedgerCloseMeta::V2`.
- `GeneralizedTransactionSet::V1` (`TransactionPhase::V0` and `TransactionPhase::V1` parallel execution stages).
- `TransactionResultResult::TxSuccess` and `TransactionResultResult::TxFeeBumpInnerSuccess` counted as successful transactions, matching `go-ingest` and `js-xdr`.
- `decode_ledger_operations` (`ops-1`) projection (`src/op_enums.rs`, `src/op_projection.rs`): exhaustive canonical mappings (`OperationType` `0..26`, `OperationResultCode` `-6..0`, `OperationResultTr` `0..26`, `TransactionResultCode` `-18..1`), fee-bump `InnerTransactionResultPair` handling, independent `TransactionMeta` `V0`–`V4` `op_meta_count`, and bounded preflight/projection limits (`32` txs, `200` ops, `24576` bytes) without truncation.

## Running Locally

```bash
cd adapters/rust-xdr-adapter
cargo fmt --check
cargo check --locked
cargo test --locked
cargo build --release --locked
```
