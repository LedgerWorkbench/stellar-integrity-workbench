# Cross-SDK Comparison Architecture

**Phase:** 7 — Independent SDK Integration & Cross-SDK Conformance
**ADR:** [`docs/architecture/adr-001-js-adapter-integration.md`](adr-001-js-adapter-integration.md)
**Comparison Schema:** [`schemas/comparison-report.schema.json`](../../schemas/comparison-report.schema.json) (`1.0.0`)

## 1. Purpose

Stellar Integrity Workbench compares two **independent** Stellar XDR implementations against the exact same immutable `LedgerCloseMeta` binary input:

1. **`go-ingest`**: Go (`github.com/stellar/go-stellar-sdk v0.9.0`) via `cmd/go-ingest-adapter`.
2. **`js-xdr`**: Node.js 24 (`@stellar/stellar-sdk@17.4.0`, exact pin) via `adapters/js-xdr-adapter/src/index.js`.

Both adapters emit `LedgerSemanticProjection` v1 (`projection_version: "1"`).

## 2. Execution & Comparison Pipeline

When `workbench-worker compare` runs:

1. **Single Verified Input:** The corpus manifest (`reportsafety.ValidateJSON` + `corpus.ValidateManifestBytes`) and `LedgerCloseMeta` binary (`localfile.Store.LoadAndVerifyInput`) are validated once.
2. **Independent Subprocess Runs:** `ProcessRunner` executes `go-ingest` and `js-xdr` in separate `0700` temp workspaces with `0400` read-only `input.xdr`, stripped environments (removing `NODE_OPTIONS`, `LD_PRELOAD`, etc.), and Protocol v1 stdin/stdout contracts.
3. **Independent Evidence Persistence:** Each adapter produces its own `<run_id>/` immutable evidence bundle and `<run_id>.json` / `<run_id>.md` reports, even if the other adapter fails.
4. **Canonical Projection Hashing:** `adapter.CanonicalProjectionHash` computes the SHA-256 of the deterministic canonical JSON representation (`adapter.CanonicalProjectionJSON`) of each `LedgerSemanticProjection`.
5. **Exact Field-by-Field Comparison:** `evidence.CompareProjections` compares every field in `LedgerSemanticProjection` v1 without sorting or type coercion:
   - `$.projection_version`
   - `$.xdr_type`
   - `$.outer_variant`
   - `$.ledger.sequence`
   - `$.ledger.protocol_version`
   - `$.ledger.close_time_unix`
   - `$.ledger.ledger_hash`
   - `$.ledger.previous_ledger_hash`
   - `$.transactions.total`
   - `$.transactions.successful`
   - `$.transactions.failed`
   - `$.transactions.hashes_truncated`
   - `$.transactions.hashes[i]` (exact processing order, up to 256 hashes)
6. **Comparison Report Persistence & Verification:** `evidence.WriteComparisonReport` validates the report with `reportsafety.ValidateValue` and `comparison-report.schema.json`, writes `<cmp_id>.json` and `<cmp_id>.md` with `O_EXCL` and `0400` permissions, and runs `evidence.VerifyComparisonReport`.

## 3. Comparison Status & Exit Code Mapping

| Comparison Status | Condition | Exit Code |
|---|---|---:|
| `match` | Both adapters completed with valid projections and zero discrepancies | `0` |
| `mismatch` | Both adapters completed with valid projections and one or more field discrepancies | `4` |
| `inconclusive` | Both adapters completed with exit `0`, but at least one `semantic_projection` was `null` | `6` |
| `failed` | At least one adapter failed execution, decoding, projection validation, or bundle persistence | `3` (or `7` if cancelled) |

## 4. Scope & Limitations

- Cross-SDK comparison covers `LedgerSemanticProjection` v1 fields only; non-projected raw XDR fields (e.g., individual operation bodies, ledger entry changes, fee details) are outside v1 projection scope.
- `js-xdr` is registered in `NewProductionRegistry` only with a trusted `node` binary path and the repository-owned `adapters/js-xdr-adapter/src/index.js` script path; CLI flags and manifests cannot override executable, script, or environment variables.
