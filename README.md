# Stellar Integrity Workbench

Stellar Integrity Workbench is a local-first conformance and regression replay engine for already-produced Stellar ledger-close metadata (`LedgerCloseMeta` XDR). It verifies immutable local inputs, runs an allowlisted ingestion adapter in a bounded subprocess, evaluates typed assertions, writes and independently verifies an immutable evidence bundle, and renders schema-validated JSON and Markdown reports.

> **Ingestion Replay Boundary:** This workbench tests how independent Stellar SDK decoders interpret already-produced `LedgerCloseMeta` XDR against pinned SDK dependencies (`github.com/stellar/go-stellar-sdk v0.9.0`, `@stellar/stellar-sdk@17.4.0`, and `stellar-xdr = "=30.0.0"`). It is **not** Stellar Consensus Protocol (SCP) consensus replay, a replacement for Stellar Core, a general-purpose indexer, a dashboard/hosted service, or a Soroban smart contract application.

## Current Implementation Status

- **Phase 6 Core Engine (Units 1–10):** Local Go CLI worker (`cmd/workbench-worker`), allowlisted Go ingestion adapter (`cmd/go-ingest-adapter`), corpus manifest validation, root-confined input verification, typed assertion engine, immutable evidence bundle writer/verifier, JSON/Markdown reporting, pre-persistence/pre-parse sensitive-content validation, and GitHub Actions CI workflow.
- **Phase 7 Cross-SDK Conformance (Units 0–8):** Independent JavaScript XDR adapter (`adapters/js-xdr-adapter`, `@stellar/stellar-sdk@17.4.0` on Node.js 24), shared `LedgerSemanticProjection` v1 canonical projection and hashing, `--adapter` selection on `run`, and `workbench-worker compare`.
- **Phase 8 Rust XDR Adapter & Multi-Way Conformance (Units 0–10):** Independent Rust XDR adapter (`adapters/rust-xdr-adapter`, `stellar-xdr = "=30.0.0"` on `rustc 1.97.1`), adapter-neutral multi-way comparison (`schemas/comparison-report-v2.schema.json` v2.0.0, `--adapters` selection, default 3-way `go-ingest,js-xdr,rust-xdr`), and v1/v2 backward-compatible verification.
- **Phase 9 Historical Protocol & Operation-Level Conformance (Units 0–8):** Opt-in `decode_ledger_operations` (`ops-1`, `schemas/operation-semantic-projection.schema.json`) across `go-ingest`, `js-xdr`, and `rust-xdr`; bounded operation-level multi-way comparison (`CompareOperationProjectionsMulti`, `comparison_context` in `ComparisonReportV2` v2.0.0); `tools/inspect-ledger-features`; and authentic historical 3-adapter `ops-1` parity (Pubnet `20000000`, `25000000`, `50496895` [`TransactionMetaV3`]; Testnet `5818357` [Op `25`], `6059628` [Op `26`]).
- **Go Toolchain:** Go 1.25+ (`go 1.25.0` in `go.mod`)
- **Node.js Toolchain:** Node.js `24.21.0` (`@stellar/stellar-sdk@17.4.0` pinned in `adapters/js-xdr-adapter/package-lock.json`)
- **Rust Toolchain:** Stable `rustc 1.97.1` / `cargo 1.97.1` (`stellar-xdr = "=30.0.0"` locked in `adapters/rust-xdr-adapter/Cargo.lock`, crate MSRV `1.87.0`)
- **Deferred (Not Yet Implemented):** Web UI/API, remote object storage, and digital signatures. No independent security audit has been performed.

## Prerequisites and Building

- **Go:** 1.25 or newer
- **Node.js & npm:** Node.js 24 (`24.21.0`) for `js-xdr` and `compare`
- **Rust & Cargo:** Stable Rust (`1.97.1`) for `rust-xdr` and `compare`
- **C compiler (`gcc`/`clang`):** Required when running `go test -race`

Build the Go and Rust binaries and install the JavaScript adapter dependencies:

```bash
mkdir -p bin artifacts
go build -o ./bin/go-ingest-adapter ./cmd/go-ingest-adapter
go build -o ./bin/workbench-worker ./cmd/workbench-worker
(cd adapters/js-xdr-adapter && npm ci)
(cd adapters/rust-xdr-adapter && cargo build --release --locked)
cp adapters/rust-xdr-adapter/target/release/rust-xdr-adapter ./bin/rust-xdr-adapter
```

Verify the build:

```bash
./bin/workbench-worker help
./bin/workbench-worker version
./bin/go-ingest-adapter help
./bin/go-ingest-adapter version
```

## Preparing Local Corpus Input and Manifest

1. Place the immutable `LedgerCloseMeta` XDR binary at a safe corpus-relative path beneath your trusted corpus root (for example, `./corpus/objects/sha256/<digest>`).
2. Create a corpus manifest JSON conforming to `schemas/corpus-manifest.schema.json` (`1.0.0`) whose `input.object_path`, `input.sha256`, and `input.byte_length` match the local file. (See [`docs/validation/ledger-sample-65695102.md`](docs/validation/ledger-sample-65695102.md) for reproducible extraction of an authentic Pubnet sample using `tools/extract-ledger-meta`; the sample binary is intentionally not committed.)

## Running a Replay or Cross-SDK Comparison Job

Single-adapter replay (`--adapter` defaults to `go-ingest`, or pass `js-xdr` / `rust-xdr`):

```bash
./bin/workbench-worker run \
  --adapter go-ingest \
  --manifest ./corpus/manifests/case.json \
  --input-root ./corpus \
  --input objects/sha256/<digest> \
  --output-dir ./artifacts
```

Cross-SDK comparison (defaults to all three registered adapters `go-ingest,js-xdr,rust-xdr`, or pass `--adapters`; `--operation` defaults to `decode_ledger_meta`, or pass `decode_ledger_operations` for `ops-1`):

```bash
./bin/workbench-worker compare \
  --manifest ./corpus/manifests/case.json \
  --input-root ./corpus \
  --input objects/sha256/<digest> \
  --output-dir ./artifacts \
  --operation decode_ledger_operations \
  --json
```

### Flags

| Flag | Description |
|---|---|
| `--manifest` | Path to the local corpus manifest JSON file (max 1 MiB, required) |
| `--input-root` | Trusted local corpus-object root directory (required) |
| `--input` | Canonical corpus-relative object path matching `input.object_path` (required) |
| `--output-dir` | Existing output directory for evidence bundles and reports (required) |
| `--adapter` | Registered adapter ID for `run`: `go-ingest` (default), `js-xdr`, or `rust-xdr` |
| `--adapters` | Comma-separated registered adapter IDs for `compare` (default: `go-ingest,js-xdr,rust-xdr`) |
| `--operation` | Adapter operation: `decode_ledger_meta` (default, v1) or `decode_ledger_operations` (`ops-1`) |
| `--json` | Emit a single JSON report (or sanitized JSON error envelope) to stdout |
| `--timeout-ms` | Adapter execution timeout in milliseconds (default: `30000`, max: `3600000`) |
| `--max-input-bytes` | Maximum allowed input bytes (default: `67108864` / 64 MiB, max: `1073741824`) |
| `--max-output-bytes` | Maximum allowed adapter stdout bytes (default: `10485760` / 10 MiB, max: `1073741824`) |

Diagnostics and structured logs are written to `stderr` (CLI logs emit sanitized error codes, exit codes, and fixed safe messages without raw untrusted error causes). Raw corpus manifests undergo pattern-based sensitive-content validation before schema parsing (defense in depth, not exhaustive secret detection) and unsafe manifests are rejected with exit code `2`. In `--json` mode, `stdout` receives exactly one JSON document.

## Output Layout

For each run, `workbench-worker` generates a unique cryptographically random `<run-id>` and writes:

```text
<output-dir>/
├── <run-id>/
│   ├── manifest.json
│   └── artifacts/
│       ├── adapter-stdout.json
│       ├── semantic-projection.json
│       └── assertions.json
├── <run-id>.json
└── <run-id>.md
```

Existing run bundles and report files are never overwritten (`O_EXCL`, `0400` permissions). Failed or cancelled runs after adapter invocation preserve `manifest.json` (`run.state: "failed"` or `"cancelled"`, `run.outcome: null`) and captured `adapter-stdout.json` unless rejected by sensitive-content validation.

## Exit Codes

| Exit Code | Meaning |
|---:|---|
| `0` | Completed run with `pass` |
| `1` | Invalid command, missing required flags, or usage error |
| `2` | Invalid manifest, missing/unsafe input, input too large, byte-length mismatch, SHA-256 mismatch, or unsafe report/manifest content |
| `3` | Adapter unavailable, timeout, process failure, unsupported format/operation, or invalid adapter response/projection |
| `4` | Completed run with `regression` |
| `5` | Internal failure, assertion evaluation error, evidence write/verification failure, or report-generation failure |
| `6` | Completed run with `inconclusive` outcome |
| `7` | Cancelled run |
| `8` | Completed run with `not_applicable` outcome |

## Running Tests and Validation

```bash
(cd adapters/js-xdr-adapter && npm ci && npm run check && npm test)
(cd adapters/rust-xdr-adapter && cargo fmt --check && cargo check --locked && cargo test --locked && cargo build --release --locked)
gofmt -l .
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
go build ./...
go mod verify
```

## Documentation Index

- [`ARCHITECTURE.md`](ARCHITECTURE.md) — System components, trust boundaries, and package map
- [`SECURITY.md`](SECURITY.md) — Threat model, implemented controls, limitations, and disclosure policy
- [`CONTRIBUTING.md`](CONTRIBUTING.md) — Development setup, validation checks, and corpus contribution rules
- [`CHANGELOG.md`](CHANGELOG.md) — Implemented changes in `Unreleased`
- [`docs/evidence-policy.md`](docs/evidence-policy.md) — Corpus evidence classification and provenance policy
- [`corpus/README.md`](corpus/README.md) — Corpus submission, validation, and review guide
- [`docs/architecture/core-engine.md`](docs/architecture/core-engine.md) — Detailed Phase 6 core engine implementation
- [`docs/architecture/replay-lifecycle.md`](docs/architecture/replay-lifecycle.md) — Execution states, outcomes, and failure handling
- [`docs/architecture/adapter-compatibility.md`](docs/architecture/adapter-compatibility.md) — Verified adapter/SDK matrix
- [`docs/architecture/cross-sdk-comparison.md`](docs/architecture/cross-sdk-comparison.md) — Cross-SDK comparison pipeline and canonical projection hashing
- [`docs/architecture/operation-projection-ops1.md`](docs/architecture/operation-projection-ops1.md) — `OperationSemanticProjection` (`ops-1`) contract, enum mappings, and resource budget
- [`docs/architecture/adr-001-js-adapter-integration.md`](docs/architecture/adr-001-js-adapter-integration.md) — ADR-001: Independent JavaScript SDK integration
- [`docs/architecture/adr-002-rust-xdr-conformance.md`](docs/architecture/adr-002-rust-xdr-conformance.md) — ADR-002: Independent Rust XDR adapter and multi-way conformance
- [`docs/architecture/adr-003-historical-protocol-regression-and-operation-level-conformance.md`](docs/architecture/adr-003-historical-protocol-regression-and-operation-level-conformance.md) — ADR-003: Historical protocol regression corpus and operation-level conformance
- [`docs/validation/ledger-sample-65695102.md`](docs/validation/ledger-sample-65695102.md) — Authentic Pubnet ledger sample provenance and local validation notes
- [`docs/validation/historical-fixture-inventory.md`](docs/validation/historical-fixture-inventory.md) — Historical fixture inventory, provenance, and three-adapter `ops-1` parity records
- [`docs/validation/unit7-scope-decision.md`](docs/validation/unit7-scope-decision.md) — Phase 9 Unit 7 evidence matrix, owner waivers, and authentic `TransactionMetaV3` verification record

## Known Limitations

- Local-only execution; remote manifest/input fetching, object storage, and digital signatures are not implemented.
- Registered production adapters are `go-ingest` (`github.com/stellar/go-stellar-sdk v0.9.0`), `js-xdr` (`@stellar/stellar-sdk@17.4.0`), and `rust-xdr` (`stellar-xdr = "=30.0.0"`).
- `ProcessRunner` provides bounded subprocess isolation, not full OS container, memory cgroup, or network-namespace isolation.
- Pattern-based sensitive-content detection in `internal/reportsafety` is defense in depth, not guaranteed identification of all possible secrets.
- The authentic Pubnet `65695102` sample binary is intentionally not committed to the repository; ordinary CI runs self-contained unit and synthetic end-to-end tests without network access.
