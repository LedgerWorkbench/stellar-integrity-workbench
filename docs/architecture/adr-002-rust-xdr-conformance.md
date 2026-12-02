# ADR-002: Independent Rust XDR Adapter and Multi-Way Conformance

**Status:** Accepted
**Date:** 2026-12-02
**Phase:** 8
**Target branch:** `feat/phase8-rust-xdr-conformance`
**Parent baseline:** `41d59c8d497de65ef502a98fd34c2d4c65c9c628`
**Supersedes:** None
**Related decision:** ADR-001 (`docs/architecture/adr-001-js-adapter-integration.md`)

## 1. Context

Phase 7 established two independent Stellar XDR implementations:

1. `go-ingest`, using `github.com/stellar/go-stellar-sdk v0.9.0`.
2. `js-xdr`, using `@stellar/stellar-sdk@17.4.0` on Node.js `24.21.0`.

Both adapters implement Adapter Process Protocol v1 and produce the shared `LedgerSemanticProjection` v1. Authentic Pubnet ledger `65695102` was independently decoded by both adapters with identical canonical projection hashes and 233/233 matching fields.

Phase 8 introduces a third independent implementation using Stellar's official Rust XDR library (`stellar-xdr`), and upgrades the comparison architecture from a hard-coded two-adapter model (`go_value` / `js_value`) to an adapter-neutral multi-way comparison model.

## 2. Goals

- Introduce an independently implemented Rust XDR adapter (`rust-xdr`) at `adapters/rust-xdr-adapter/`.
- Preserve Adapter Process Protocol v1 and `LedgerSemanticProjection` v1.
- Register `rust-xdr` through `internal/adapter.NewProductionRegistry` and execute via `ProcessRunner`.
- Support comparisons across 2–8 allowlisted adapters (`go-ingest`, `js-xdr`, `rust-xdr` by default).
- Preserve existing Phase 7 `1.0.0` report verification without reinterpretation.
- Maintain immutable evidence bundles (`O_EXCL`, `0400`) and independent verification.
- Demonstrate parity across synthetic V0, V1, and V2 fixtures and authentic Pubnet ledger `65695102`.

## 3. Rust SDK Selection (Candidate Pin Pending Unit 1 Validation)

- Upstream project: `stellar/rs-stellar-xdr` (`stellar-xdr` crate)
- Candidate dependency pin: `stellar-xdr = "=30.0.0"`
- Unit 1 must inspect the published crate's `Cargo.toml` and `rust-version`, verify compatibility with the installed stable Rust toolchain, confirm `LedgerCloseMeta` V0/V1/V2 types and explicit decode limits + trailing-byte rejection, commit `Cargo.lock`, and record verified versions.

## 4. Rust Adapter Architecture

- Location: `adapters/rust-xdr-adapter/`
- Independently compiled Rust executable; must not invoke or share decoding logic with Go or JavaScript adapters.
- Independently parses one Protocol v1 JSON request, verifies `input_path`, byte length, and SHA-256, decodes `LedgerCloseMeta` (V0, V1, V2) with explicit limits, enforces the 256-hash projection limit with `hashes_truncated`, and emits `LedgerSemanticProjection` v1 and a Protocol v1 response.

## 5. Trusted Production Registration

- Adapter ID: `rust-xdr`
- Registered in `internal/adapter.NewProductionRegistry` with trusted executable resolution (mirroring the worker's co-located adapter resolution pattern), fixed arguments, stripped environment, and `ProcessRunner` execution (no shell, no user-supplied executable paths or manifests).

## 6. CLI Selection & Multi-Way Comparison Architecture

### 6.1 CLI Selection
- `workbench-worker compare` defaults to all production-registered adapters in deterministic order (`go-ingest`, `js-xdr`, `rust-xdr`).
- Support optional `--adapters` flag (e.g., `--adapters go-ingest,js-xdr`).
- Validate every requested adapter against `NewProductionRegistry`; reject unknown or duplicate adapters before execution.
- Keep `workbench-worker run` defaulting to `go-ingest`.

### 6.2 Adapter-Neutral Multi-Way Comparison
- Each compared field stores values keyed by `adapter_id` (no hard-coded language-specific fields).
- Disagreements record distinct value groups and the adapters responsible, preserving projection field order and transaction processing order without sorting hashes or coercing types.
- Overall comparison status semantics:
  - `match`: every required adapter completed and all projections agree.
  - `mismatch`: every required adapter completed, but projections disagree.
  - `failed`: at least one required adapter failed execution, decoding, projection validation, or bundle persistence (never silently omitted to manufacture a match).
  - `inconclusive`: a valid comparison cannot be established because required projection data is unavailable and no more specific operational failure classification applies.

## 7. Comparison Schema Versioning

- Preserve `schemas/comparison-report.schema.json` as version `1.0.0`.
- Add `schemas/comparison-report-v2.schema.json` as version `2.0.0` supporting 2–8 allowlisted adapters, unique adapter IDs and run IDs, adapter-keyed field values, and disagreement records.
- Dispatch decoding and verification based on `schema_version` (`1.0.0` vs `2.0.0`), preserving existing v1 report verification without reinterpretation.

## 8. Implementation Units

| Unit | Scope |
|---|---|
| 0 | Accept ADR-002 and create `feat/phase8-rust-xdr-conformance` |
| 1 | Rust toolchain and `stellar-xdr` dependency validation + `Cargo.lock` |
| 2 | Rust Protocol v1 implementation |
| 3 | Rust XDR decoding (V0/V1/V2, limits, trailing-byte rejection) |
| 4 | Rust semantic projection v1 and parity |
| 5 | Production registry integration (`rust-xdr`) |
| 6 | Multi-way comparison model |
| 7 | Versioned v2 report schema and v1/v2 verifier |
| 8 | Worker CLI integration (`--adapters`, 3-way default) |
| 9 | Authentic Pubnet ledger `65695102` three-way conformance |
| 10 | CI, security, documentation, clean-clone verification, and `PROJECT-STATUS.md` |
