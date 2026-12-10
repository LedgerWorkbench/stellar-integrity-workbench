# Architecture Overview

Stellar Integrity Workbench is a local-first conformance and regression replay engine for already-produced Stellar `LedgerCloseMeta` XDR data.

## Core Pipeline and Boundaries

```text
Corpus Manifest (JSON) + Local Corpus Root (os.Root)
   │
   ▼
[1] Pre-Parse Safety & Manifest Validation (reportsafety.ValidateJSON -> corpus.ValidateManifestBytes)
   │
   ▼
[2] Root-Confined Input Verification (internal/source/localfile -> VerifiedInput)
   │
   ▼
[3] Allowlisted Adapter Execution (internal/adapter.ProcessRunner -> go-ingest / js-xdr / rust-xdr)
   │   • Per-run 0700 temp dir, 0400 read-only input.xdr, stripped env
   │   • JSON stdin/stdout Protocol v1, bounded stdout/stderr, hard timeout/cancellation
   │   • XDR decoding via go-stellar-sdk v0.9.0, @stellar/stellar-sdk@17.4.0, or stellar-xdr 30.0.0 (V0/V1/V2)
   ▼
[4] Typed Assertion Evaluation (internal/assertion -> domain.RunOutcome)
   │
   ▼
[5] Pre-Persistence Safety & Immutable Evidence Bundle (internal/reportsafety -> internal/evidence)
   │   • Validates in-memory manifest + JSON artifacts before creating <output-dir>/<run-id>/
   │   • Exclusive writes (O_EXCL, 0400) + independent VerifyBundle
   ▼
[6] Deterministic Reporting (internal/reporting)
       • <output-dir>/<run-id>.json (schema-validated against evidence-bundle.schema.json)
       • <output-dir>/<run-id>.md (Markdown-escaped)
```

## Components

| Component | Package / Path | Responsibility |
|---|---|---|
| Worker CLI | `cmd/workbench-worker` | Orchestrates local replay (`run`) and cross-SDK comparison (`compare`) runs, maps errors to documented exit codes, and emits sanitized logs/JSON error envelopes. |
| Go Ingestion Adapter | `cmd/go-ingest-adapter`, `internal/adapter/goingest` | Reads one Protocol v1 JSON request on stdin, verifies `input.xdr` size and SHA-256, decodes `LedgerCloseMeta` (V0/V1/V2) via `xdr.SafeUnmarshal` and `ingest/ledger.TransactionCounts`, and emits `LedgerSemanticProjection` v1 (`decode_ledger_meta`) or `OperationSemanticProjection` `ops-1` (`decode_ledger_operations`). |
| JavaScript XDR Adapter | `adapters/js-xdr-adapter` | Independent Node.js 24 adapter using `@stellar/stellar-sdk@17.4.0` to decode `LedgerCloseMeta` (V0/V1/V2) from `input.xdr` and emit `LedgerSemanticProjection` v1 or `OperationSemanticProjection` `ops-1` under Protocol v1. |
| Rust XDR Adapter | `adapters/rust-xdr-adapter` | Independent compiled Rust adapter using `stellar-xdr = "=30.0.0"` (`Limits::depth=500`, `Limits::len`) to decode `LedgerCloseMeta` (V0/V1/V2) and emit `LedgerSemanticProjection` v1 or `OperationSemanticProjection` `ops-1` under Protocol v1. |
| Adapter Protocol & Runner | `internal/adapter` | Defines Protocol v1 schemas/types, shared `LedgerSemanticProjection` v1 and `OperationSemanticProjection` (`ops-1`) canonicalizers and enum mappings, production allowlist registry (`go-ingest`, `js-xdr`, and `rust-xdr`), per-run temp workspace staging, bounded stdout/stderr capture, and response cross-validation. |
| Corpus & Domain | `internal/corpus`, `internal/domain` | Validates `corpus-manifest.schema.json` (`1.0.0`), enforces provenance/classification rules, validates relative object paths, and defines `RunState`, `RunOutcome`, and assertion types. |
| Local File Source | `internal/source/localfile` | Confines corpus reads with Go 1.25 `os.Root`, rejects non-regular files (using non-blocking I/O on POSIX), enforces bounded reads, and returns immutable `VerifiedInput`. |
| Assertion Engine | `internal/assertion` | Evaluates the 5 typed assertion kinds against `SemanticProjection` and `VerifiedInput.SHA256()`, handling bounded transaction hash truncation (`inconclusive` when absent from a truncated list). |
| Evidence Bundle | `internal/evidence` | Writes immutable `<run-id>/manifest.json` and `artifacts/` (`O_EXCL`, `0400`), recalculates completed-run assertions, compares cross-SDK projections (`CompareProjectionsMulti`, `CompareOperationProjectionsMulti`, `WriteComparisonReportV2`), and verifies bundles/reports read-only. |
| Report Safety | `internal/reportsafety` | Scans canonical JSON (`json.Decoder.UseNumber()`) for local paths, bearer tokens, credential assignments, PEM headers, Stellar seeds, and sensitive URL/object keys before evidence persistence, report rendering, and manifest parsing. |
| Reporting | `internal/reporting` | Pure renderers for schema-validated JSON and escaped Markdown reports from a verified `*evidence.Manifest`. |
| Schemas | `schemas/` | Embedded JSON Schema Draft 2020-12 definitions (`corpus-manifest.schema.json`, `adapter-request.schema.json`, `adapter-result.schema.json`, `evidence-bundle.schema.json`, `comparison-report.schema.json`, `comparison-report-v2.schema.json`, `operation-semantic-projection.schema.json`). |

## Detailed Architecture Documents

- [`docs/architecture/core-engine.md`](docs/architecture/core-engine.md) — End-to-end Phase 6 core engine implementation details
- [`docs/architecture/cross-sdk-comparison.md`](docs/architecture/cross-sdk-comparison.md) — Cross-SDK comparison pipeline and canonical projection hashing
- [`docs/architecture/operation-projection-ops1.md`](docs/architecture/operation-projection-ops1.md) — `OperationSemanticProjection` (`ops-1`) contract, enum mappings, and resource budget
- [`docs/architecture/adr-001-js-adapter-integration.md`](docs/architecture/adr-001-js-adapter-integration.md) — ADR-001: Independent JavaScript SDK integration
- [`docs/architecture/adr-002-rust-xdr-conformance.md`](docs/architecture/adr-002-rust-xdr-conformance.md) — ADR-002: Independent Rust XDR adapter and multi-way conformance
- [`docs/architecture/adr-003-historical-protocol-regression-and-operation-level-conformance.md`](docs/architecture/adr-003-historical-protocol-regression-and-operation-level-conformance.md) — ADR-003: Historical protocol regression corpus and operation-level conformance
- [`docs/architecture/replay-lifecycle.md`](docs/architecture/replay-lifecycle.md) — Execution state machine, outcome derivation, and failure/cancellation semantics
- [`docs/architecture/adapter-protocol.md`](docs/architecture/adapter-protocol.md) — Adapter Process Protocol v1 contract
- [`docs/architecture/adapter-compatibility.md`](docs/architecture/adapter-compatibility.md) — Verified adapter and SDK compatibility matrix
- [`docs/architecture/assertion-engine.md`](docs/architecture/assertion-engine.md) — Assertion evaluation semantics and truncation rules
- [`docs/architecture/evidence-bundle.md`](docs/architecture/evidence-bundle.md) — Evidence bundle layout, immutability, and verification
- [`docs/architecture/reporting.md`](docs/architecture/reporting.md) — JSON/Markdown rendering and escaping
- [`docs/input-verification.md`](docs/input-verification.md) — Local corpus input confinement and integrity verification
- [`docs/evidence-policy.md`](docs/evidence-policy.md) — Corpus classification and provenance policy
