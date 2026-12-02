# Cross-SDK Comparison Architecture

**Phase:** 8 — Independent Rust XDR Adapter & Multi-Way Conformance
**ADRs:** [`adr-001-js-adapter-integration.md`](adr-001-js-adapter-integration.md), [`adr-002-rust-xdr-conformance.md`](adr-002-rust-xdr-conformance.md)
**Comparison Schemas:** [`schemas/comparison-report.schema.json`](../../schemas/comparison-report.schema.json) (`1.0.0`), [`schemas/comparison-report-v2.schema.json`](../../schemas/comparison-report-v2.schema.json) (`2.0.0`)

## 1. Purpose

Stellar Integrity Workbench compares **independent** Stellar XDR implementations against the exact same immutable `LedgerCloseMeta` binary input:

1. **`go-ingest`**: Go (`github.com/stellar/go-stellar-sdk v0.9.0`) via `cmd/go-ingest-adapter`.
2. **`js-xdr`**: Node.js 24 (`@stellar/stellar-sdk@17.4.0`, exact pin) via `adapters/js-xdr-adapter/src/index.js`.
3. **`rust-xdr`**: Rust (`stellar-xdr = "=30.0.0"`, `rustc 1.97.1`) via `adapters/rust-xdr-adapter`.

All adapters emit `LedgerSemanticProjection` v1 (`projection_version: "1"`).

## 2. Execution & Comparison Pipeline

When `workbench-worker compare` runs (defaulting to `go-ingest,js-xdr,rust-xdr`, or a validated `--adapters` subset of 2–8 allowlisted adapters):

1. **Single Verified Input:** The corpus manifest (`reportsafety.ValidateJSON` + `corpus.ValidateManifestBytes`) and `LedgerCloseMeta` binary (`localfile.Store.LoadAndVerifyInput`) are validated once.
2. **Independent Subprocess Runs:** `ProcessRunner` executes each allowlisted adapter in separate `0700` temp workspaces with `0400` read-only `input.xdr`, stripped environments, and Protocol v1 stdin/stdout contracts.
3. **Independent Evidence Persistence:** Each adapter produces its own `<run_id>/` immutable evidence bundle and `<run_id>.json` / `<run_id>.md` reports, even if another adapter fails.
4. **Canonical Projection Hashing:** `adapter.CanonicalProjectionHash` computes the SHA-256 of `adapter.CanonicalProjectionJSON` for each `LedgerSemanticProjection`.
5. **Adapter-Neutral Field Comparison:** `evidence.CompareProjectionsMulti` compares every field in `LedgerSemanticProjection` v1 in deterministic order without sorting hashes or coercing types, storing values keyed by `adapter_id` and grouping disagreements with the responsible adapter IDs.
6. **Versioned Persistence & Verification:** `evidence.WriteComparisonReportV2` writes `schema_version: "2.0.0"` (`comparison-report-v2.schema.json`), and `evidence.VerifyComparisonReport` dispatches by `schema_version` (`1.0.0` vs `2.0.0`) to preserve Phase 7 v1 report verification without reinterpretation.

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
