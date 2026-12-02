# Changelog

All notable changes to Stellar Integrity Workbench are documented in this file.

## Unreleased

### Added
- **Corpus Manifest & Domain Model (Units 1–2):** Draft 2020-12 `schemas/corpus-manifest.schema.json` (`1.0.0`), `internal/corpus` validation and canonical relative path checks, and `internal/domain` types (`Case`, `Run`, `RunState`, `RunOutcome`, `AssertionExpectation`, `AssertionResult`, `SemanticProjection`).
- **Local File Source (Unit 3):** `internal/source/localfile` with Go 1.25 `os.Root` confinement, non-blocking regular-file checks, bounded streaming reads (`DefaultMaxBytes = 64 MiB`), SHA-256 verification, and immutable `VerifiedInput`.
- **Adapter Protocol v1 & Process Runner (Unit 4):** `schemas/adapter-request.schema.json`, `schemas/adapter-result.schema.json`, strict single-document JSON decoding, production allowlist registry (`go-ingest` only), and `internal/adapter.ProcessRunner` with per-run `0700` temp dirs, `0400` read-only input staging, stripped environment, bounded stdout/stderr, and hard timeouts/cancellation.
- **Go Ingestion Adapter (Unit 5):** `internal/adapter/goingest` and `cmd/go-ingest-adapter` decoding `LedgerCloseMeta` V0/V1/V2 via `github.com/stellar/go-stellar-sdk v0.9.0` (`xdr.SafeUnmarshal` and `ingest/ledger.TransactionCounts`) into `projection_version: "1"`, plus reproducible extraction helper `tools/extract-ledger-meta`.
- **Assertion Engine (Unit 6):** `internal/assertion` evaluating `ledger_sequence_equals`, `transaction_count_equals`, `transaction_hash_present`, `decoded_type_equals`, and `input_hash_equals` with deterministic ordering and hash-truncation handling.
- **Immutable Evidence Bundles (Unit 7):** `schemas/evidence-bundle.schema.json` (`1.0.0`), `internal/evidence.WriteBundle` (`O_EXCL`, `0400`, assertion recalculation, raw stdout preservation), and read-only `VerifyBundle`.
- **JSON & Markdown Reporting (Unit 8):** `internal/reporting` (`RenderJSON`, `RenderMarkdown`) and shared `internal/reportsafety` sensitive-content validation.
- **Worker CLI & Pre-Persistence Safety (Unit 9):** `cmd/workbench-worker` end-to-end local replay pipeline, failed-run evidence preservation on downstream errors, pre-parse raw manifest safety scanning, and sanitized CLI error logging.
- **CI & Documentation (Unit 10):** `.github/workflows/core-ci.yml` pinned to verified action commit SHAs, plus `ARCHITECTURE.md`, `SECURITY.md`, `CONTRIBUTING.md`, `CHANGELOG.md`, `docs/architecture/replay-lifecycle.md`, and `corpus/README.md`.
- **Phase 7 — Independent JavaScript SDK Integration & Cross-SDK Conformance:**
  - `docs/architecture/adr-001-js-adapter-integration.md` and `docs/architecture/cross-sdk-comparison.md`.
  - Shared `LedgerSemanticProjection` v1 parser, validator, and canonical SHA-256 hasher (`internal/adapter/projection.go`).
  - Independent Node.js 24 adapter (`adapters/js-xdr-adapter`) pinned to `@stellar/stellar-sdk@17.4.0` supporting `LedgerCloseMeta` V0/V1/V2.
  - Allowlisted `js-xdr` registration in `internal/adapter.NewProductionRegistry` and `ProcessRunner` fixed-argument execution.
  - Generic `SupportedAssertionKinds` in `internal/evidence`, `schemas/comparison-report.schema.json` (`1.0.0`), and `internal/evidence/compare.go`.
  - `workbench-worker run --adapter go-ingest|js-xdr` and `workbench-worker compare` CLI subcommand with parity, discrepancy, partial-failure, and environment-isolation tests.
- **Phase 8 — Independent Rust XDR Adapter & Multi-Way Conformance:**
  - `docs/architecture/adr-002-rust-xdr-conformance.md` (`Accepted`).
  - Independent Rust XDR adapter (`adapters/rust-xdr-adapter`) pinned to `stellar-xdr = "=30.0.0"` (`Cargo.lock`) on stable `rustc 1.97.1`, decoding `LedgerCloseMeta` V0/V1/V2 with explicit limits and trailing-byte rejection.
  - Allowlisted `rust-xdr` registration in `internal/adapter.NewProductionRegistry` and `ProcessRunner` integration.
  - Adapter-neutral multi-way comparison (`internal/evidence/compare_v2.go`), `schemas/comparison-report-v2.schema.json` (`2.0.0`), and `schema_version`-dispatched `VerifyComparisonReport` (`1.0.0` and `2.0.0`).
  - `workbench-worker compare` defaulting to all registered adapters (`go-ingest,js-xdr,rust-xdr`) with optional `--adapters` selection, plus three-way synthetic and authentic Pubnet ledger `65695102` parity verification.
