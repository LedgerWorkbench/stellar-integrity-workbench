# Cross-SDK Comparison Architecture

**Phase:** 8–9 — Multi-Way Conformance (`v1` and `ops-1`)
**ADRs:** [`adr-001-js-adapter-integration.md`](adr-001-js-adapter-integration.md), [`adr-002-rust-xdr-conformance.md`](adr-002-rust-xdr-conformance.md)
**Comparison Schemas:** [`schemas/comparison-report.schema.json`](../../schemas/comparison-report.schema.json) (`1.0.0`), [`schemas/comparison-report-v2.schema.json`](../../schemas/comparison-report-v2.schema.json) (`2.0.0`)

## 1. Purpose

Stellar Integrity Workbench compares **independent** Stellar XDR implementations against the exact same immutable `LedgerCloseMeta` binary input:

1. **`go-ingest`**: Go (`github.com/stellar/go-stellar-sdk v0.9.0`) via `cmd/go-ingest-adapter`.
2. **`js-xdr`**: Node.js 24 (`@stellar/stellar-sdk@17.4.0`, exact pin) via `adapters/js-xdr-adapter/src/index.js`.
3. **`rust-xdr`**: Rust (`stellar-xdr = "=30.0.0"`, `rustc 1.97.1`) via `adapters/rust-xdr-adapter`.

All adapters emit `LedgerSemanticProjection` v1 (`projection_version: "1"`, default `decode_ledger_meta`) and opt-in `OperationSemanticProjection` (`projection_version: "ops-1"`, `decode_ledger_operations`; see [`operation-projection-ops1.md`](operation-projection-ops1.md)).

## 2. Execution & Comparison Pipeline

When `workbench-worker compare` runs (defaulting to `go-ingest,js-xdr,rust-xdr`, or a validated `--adapters` subset of 2–8 allowlisted adapters):

1. **Single Verified Input:** The corpus manifest (`reportsafety.ValidateJSON` + `corpus.ValidateManifestBytes`) and `LedgerCloseMeta` binary (`localfile.Store.LoadAndVerifyInput`) are validated once.
2. **Independent Subprocess Runs:** `ProcessRunner` executes each allowlisted adapter in separate `0700` temp workspaces with `0400` read-only `input.xdr`, stripped environments, and Protocol v1 stdin/stdout contracts.
3. **Independent Evidence Persistence:** Each adapter produces its own `<run_id>/` immutable evidence bundle and `<run_id>.json` / `<run_id>.md` reports, even if another adapter fails.
4. **Canonical Projection Hashing:** `adapter.CanonicalProjectionHash` (v1) and `adapter.CanonicalOperationProjectionHash` (`ops-1`) compute the SHA-256 of canonical projection JSON.
5. **Adapter-Neutral Field Comparison:** `evidence.CompareProjectionsMulti` (v1) and `evidence.CompareOperationProjectionsMulti` (`ops-1`) compare every projected field in deterministic order without sorting ordered arrays or coercing types, storing values keyed by `adapter_id` and grouping disagreements with the responsible adapter IDs.
6. **Versioned Persistence & Verification:** `evidence.WriteComparisonReportV2` writes `schema_version: "2.0.0"` (`comparison-report-v2.schema.json`) with required trusted `comparison_context` (`{ operation, projection_version }`), and `evidence.VerifyComparisonReport` dispatches by `schema_version` (`1.0.0` vs `2.0.0`, accepting legacy v2.0.0 reports without `comparison_context`) to preserve Phase 7/8 report verification without reinterpretation.

## 3. Comparison Status & Exit Code Mapping

When `workbench-worker compare` runs across the selected allowlisted adapters (2–8 adapters; default: all 3 registered adapters `go-ingest,js-xdr,rust-xdr`):

| Comparison Status | Condition | Exit Code |
|---|---|---:|
| `match` | All selected adapters completed with valid projections and zero discrepancies | `0` |
| `mismatch` | All selected adapters completed with valid projections and one or more field discrepancies | `4` |
| `inconclusive` | All selected adapters completed with exit `0`, but at least one `semantic_projection` was `null` | `6` |
| `failed` | At least one selected adapter failed execution, decoding, projection validation, or bundle persistence | `3` (or `7` if cancelled) |

## 4. Scope & Limitations

- **`decode_ledger_meta` (`v1`, default):** Compares `LedgerSemanticProjection` v1 fields (header metadata, transaction counts, and up to 256 ordered transaction hashes) only.
- **`decode_ledger_operations` (`ops-1`, opt-in):** Compares bounded `OperationSemanticProjection` fields (ledger metadata, complete `tx_set_summary`, ordered `tx_processing` up to 32 entries, and ordered `op_result_codes` up to 200 total operations within 24,576 serialized bytes) without silent truncation. Non-projected raw XDR fields (such as full operation bodies, `MuxedAccount` values, and `LedgerEntryChange` trees) remain outside `ops-1` scope, and Protocol v1 does not pass a `network_passphrase` to correlate `tx_set` envelopes with `tx_processing` entries.
- `js-xdr` is registered in `NewProductionRegistry` only with a trusted `node` binary path and the repository-owned `adapters/js-xdr-adapter/src/index.js` script path; CLI flags and manifests cannot override executable, script, or environment variables.
