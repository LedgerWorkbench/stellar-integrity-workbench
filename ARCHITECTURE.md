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
[3] Allowlisted Adapter Execution (internal/adapter.ProcessRunner -> cmd/go-ingest-adapter)
   │   • Per-run 0700 temp dir, 0400 read-only input.xdr, stripped env
   │   • JSON stdin/stdout Protocol v1, bounded stdout/stderr, hard timeout/cancellation
   │   • XDR decoding via github.com/stellar/go-stellar-sdk v0.9.0 (V0/V1/V2)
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
| Worker CLI | `cmd/workbench-worker` | Orchestrates local replay runs, maps errors to documented exit codes, and emits sanitized logs/JSON error envelopes. |
| Go Ingestion Adapter | `cmd/go-ingest-adapter`, `internal/adapter/goingest` | Reads one Protocol v1 JSON request on stdin, verifies `input.xdr` size and SHA-256, decodes `LedgerCloseMeta` (V0/V1/V2) via `xdr.SafeUnmarshal` and `ingest/ledger.TransactionCounts`, and emits a bounded `SemanticProjection`. |
| Adapter Protocol & Runner | `internal/adapter` | Defines Protocol v1 schemas/types, production allowlist registry (`go-ingest` only), per-run temp workspace staging, bounded stdout/stderr capture, and response cross-validation. |
| Corpus & Domain | `internal/corpus`, `internal/domain` | Validates `corpus-manifest.schema.json` (`1.0.0`), enforces provenance/classification rules, validates relative object paths, and defines `RunState`, `RunOutcome`, and assertion types. |
| Local File Source | `internal/source/localfile` | Confines corpus reads with Go 1.25 `os.Root`, rejects non-regular files (using non-blocking I/O on POSIX), enforces bounded reads, and returns immutable `VerifiedInput`. |
| Assertion Engine | `internal/assertion` | Evaluates the 5 typed assertion kinds against `SemanticProjection` and `VerifiedInput.SHA256()`, handling bounded transaction hash truncation (`inconclusive` when absent from a truncated list). |
| Evidence Bundle | `internal/evidence` | Writes immutable `<run-id>/manifest.json` and `artifacts/` (`O_EXCL`, `0400`), recalculates completed-run assertions, and verifies bundles read-only (`VerifyBundle`). |
| Report Safety | `internal/reportsafety` | Scans canonical JSON (`json.Decoder.UseNumber()`) for local paths, bearer tokens, credential assignments, PEM headers, Stellar seeds, and sensitive URL/object keys before evidence persistence, report rendering, and manifest parsing. |
| Reporting | `internal/reporting` | Pure renderers for schema-validated JSON and escaped Markdown reports from a verified `*evidence.Manifest`. |
| Schemas | `schemas/` | Embedded JSON Schema Draft 2020-12 definitions (`corpus-manifest.schema.json`, `adapter-request.schema.json`, `adapter-result.schema.json`, `evidence-bundle.schema.json`). |

## Detailed Architecture Documents

- [`docs/architecture/core-engine.md`](docs/architecture/core-engine.md) — End-to-end Phase 6 core engine implementation details
- [`docs/architecture/replay-lifecycle.md`](docs/architecture/replay-lifecycle.md) — Execution state machine, outcome derivation, and failure/cancellation semantics
- [`docs/architecture/adapter-protocol.md`](docs/architecture/adapter-protocol.md) — Adapter Process Protocol v1 contract
- [`docs/architecture/adapter-compatibility.md`](docs/architecture/adapter-compatibility.md) — Verified adapter and SDK compatibility matrix
- [`docs/architecture/assertion-engine.md`](docs/architecture/assertion-engine.md) — Assertion evaluation semantics and truncation rules
- [`docs/architecture/evidence-bundle.md`](docs/architecture/evidence-bundle.md) — Evidence bundle layout, immutability, and verification
- [`docs/architecture/reporting.md`](docs/architecture/reporting.md) — JSON/Markdown rendering and escaping
- [`docs/input-verification.md`](docs/input-verification.md) — Local corpus input confinement and integrity verification
- [`docs/evidence-policy.md`](docs/evidence-policy.md) — Corpus classification and provenance policy
