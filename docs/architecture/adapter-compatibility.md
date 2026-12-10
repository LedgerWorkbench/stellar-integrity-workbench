# Adapter Compatibility Matrix

**Last Updated:** Phase 9 (Unit 8)

> **Note:** Claims below reflect only behaviour verified by the implemented adapters and their test suites. Compatibility with all Stellar protocol versions or arbitrary future XDR variants is not claimed.

## 1. Registered Production Adapters

| Adapter ID | Runtime / Binary | Language | Pinned SDK Dependency | Supported Operations | Status |
|---|---|---|---|---|---|
| `go-ingest` | `go-ingest-adapter` | Go 1.25 | `github.com/stellar/go-stellar-sdk v0.9.0` | `decode_ledger_meta`, `decode_ledger_operations` | Implemented: `LedgerCloseMeta` V0/V1/V2 XDR decoding (`xdr.SafeUnmarshal`), `projection_version: "1"` and `"ops-1"` |
| `js-xdr` | `node` + `adapters/js-xdr-adapter/src/index.js` | Node.js 24 (`24.21.0`) | `@stellar/stellar-sdk@17.4.0` | `decode_ledger_meta`, `decode_ledger_operations` | Implemented: `LedgerCloseMeta` V0/V1/V2 XDR decoding (`xdr.LedgerCloseMeta.fromXdr`), `projection_version: "1"` and `"ops-1"` |
| `rust-xdr` | `rust-xdr-adapter` | Rust (`1.97.1`, crate MSRV `1.87.0`) | `stellar-xdr = "=30.0.0"` | `decode_ledger_meta`, `decode_ledger_operations` | Implemented: `LedgerCloseMeta` V0/V1/V2 XDR decoding (`LedgerCloseMeta::from_xdr` with `Limits`), `projection_version: "1"` and `"ops-1"` |

### `go-ingest` Verified Scope & Limitations
- **Verified:** Local regular-file/size/SHA-256 checks, `xdr.SafeUnmarshal` into `xdr.LedgerCloseMeta` (V0, V1, V2), `ingest/ledger.TransactionCounts`, and bounded semantic projection (up to 256 processing-order transaction hashes).
- **Limitations:** Does not invoke `ingest.NewLedgerTransactionReaderFromLedgerCloseMeta` because Protocol v1 does not carry a network passphrase. Unsupported outer/inner XDR variants are rejected with structured errors.

### `js-xdr` Verified Scope & Limitations
- **Verified:** Single-document stdin/stdout Protocol v1 handling, bounded `input.xdr` size and SHA-256 verification, `xdr.LedgerCloseMeta.fromXdr` (V0, V1, V2 including generalized tx sets and parallel tx execution stages), transaction count classification (`txSuccess`, `txFeeBumpInnerSuccess`, and failures), and bounded processing-order transaction hashes (up to 256).
- **Limitations:** Registered only when trusted `node` and repository-owned `adapters/js-xdr-adapter/src/index.js` paths are configured; CLI flags and manifests cannot override executable, script, or `NODE_OPTIONS`.

### `rust-xdr` Verified Scope & Limitations
- **Verified:** Single-document stdin/stdout Protocol v1 handling, bounded `input.xdr` size and SHA-256 verification, `LedgerCloseMeta::from_xdr` with explicit `Limits { depth: 500, len }` (V0, V1, V2 including parallel tx phases) and trailing-byte rejection, transaction count classification (`TxSuccess`, `TxFeeBumpInnerSuccess`, and failures), and bounded processing-order transaction hashes (up to 256).
- **Limitations:** Registered only with a trusted compiled executable path; CLI flags and manifests cannot supply executable paths.

## 2. Test-Only Helpers

The `internal/adapter` test suite builds an isolated, test-only helper binary inside `TestMain` solely to verify `ProcessRunner` behavior (success, failure, malformed JSON, trailing JSON, identity/hash mismatches, timeout, cancellation, oversized stdout, and oversized stderr).

- This helper exists only in `internal/adapter/process_runner_test.go`.
- It is **never** registered in `NewProductionRegistry`.
- It is **not** a Stellar SDK or XDR conformance adapter.
