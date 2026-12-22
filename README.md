# Stellar Integrity Workbench

[![Core Engine CI](https://github.com/LedgerWorkbench/stellar-integrity-workbench/actions/workflows/core-ci.yml/badge.svg?branch=main)](https://github.com/LedgerWorkbench/stellar-integrity-workbench/actions/workflows/core-ci.yml)
[![Documentation](https://github.com/LedgerWorkbench/stellar-integrity-workbench/actions/workflows/docs.yml/badge.svg?branch=main)](https://ledgerworkbench.github.io/stellar-integrity-workbench/)
[![License: Apache-2.0](https://img.shields.io/badge/License-Apache--2.0-blue.svg)](LICENSE)

**Stellar Integrity Workbench** is a local-first cross-SDK conformance and regression replay workbench for already-produced Stellar `LedgerCloseMeta` XDR data.

**Full Documentation:** [https://ledgerworkbench.github.io/stellar-integrity-workbench/](https://ledgerworkbench.github.io/stellar-integrity-workbench/)

> **Scope Boundary:** This workbench verifies how independent Stellar SDK decoders (`github.com/stellar/go-stellar-sdk v0.9.0`, `@stellar/stellar-sdk@17.4.0`, and `stellar-xdr = "=30.0.0"`) interpret identical immutable `LedgerCloseMeta` XDR binaries. It is **not** Stellar Consensus Protocol (SCP) consensus replay, a replacement for Stellar Core, a general-purpose indexer, a hosted service, a dashboard, or a Soroban smart contract application.

---

## Quick Demo

Run a single command to download an authentic Stellar Testnet ledger and verify three-adapter cross-SDK parity:

```bash
./demo.sh
```

**Prerequisites:** Go 1.25+, Node.js 24+, Rust 1.87+ (stable), Python 3, `curl`, `zstd`, `awk`, and internet access. For SHA-256 verification, the script uses `sha256sum` on Linux or `shasum -a 256` on macOS. On macOS, install `zstd` with `brew install zstd` when it is not already available.

**What it does:**

1. Downloads Testnet ledger `5818357` (Protocol 30, `LedgerCloseMetaV2`) from [AWS Public Blockchain](https://registry.opendata.aws/aws-public-blockchain/) (~25 KB compressed).
2. Verifies the downloaded archive against its recorded SHA-256 digest.
3. Extracts the standalone `LedgerCloseMeta` XDR binary and verifies its exact size (`350,076` bytes) and SHA-256.
4. Builds the workbench worker and all three adapters from source.
5. Runs a three-way `decode_ledger_operations` (`ops-1`) comparison across `go-ingest` (Go SDK v0.9.0), `js-xdr` (@stellar/stellar-sdk 17.4.0), and `rust-xdr` (stellar-xdr 30.0.0).
6. Reports the comparison outcome, field comparison count, discrepancy count, and verified transaction references.

**Expected output:** `match` with `158` field comparisons, `0` discrepancies. The ledger contains 20 transactions including two `EXTEND_FOOTPRINT_TTL` (operation type 25) operations with verified Testnet transaction hashes.

**Authentic vs. synthetic:** This demo uses real Testnet network data retrieved at runtime. It requires internet access to download the fixture from AWS. The offline test suite (`go test ./... -count=1`) runs entirely without network access using synthetic fixtures — see [Testing & Validation](#testing--validation).

**Limitations:** The comparison evaluates `OperationSemanticProjection` (`ops-1`) fields only; non-projected raw XDR fields are outside projection scope. The fixture is a Testnet capture, not Pubnet. Raw XDR binaries are not committed to Git.

---

## Why Cross-SDK Verification Matters

Stellar infrastructure relies on independent Go, JavaScript/TypeScript, and Rust SDKs decoding the same `LedgerCloseMeta` XDR across evolving protocol versions (`LedgerCloseMeta` V0/V1/V2, classic/fee-bump/Soroban transactions, parallel execution phases, and `TransactionMeta` V0–V4). Subtle decoder or projection divergences—especially across historical protocol transitions or operation-level results—can go unnoticed when only ledger header hashes are checked.

Stellar Integrity Workbench provides a reproducible, offline-capable harness that:

- **Verifies local inputs strictly:** Confines corpus reads with Go 1.25 `os.Root`, rejects symlinks and non-regular files, and verifies exact byte length and SHA-256 digests before adapter execution.
- **Executes independent adapters in bounded subprocesses:** Runs allowlisted Go, JavaScript, and Rust adapters over Adapter Process Protocol v1 (`stdin`/`stdout` JSON) with stripped environments, `0700` per-run workspaces, `0400` staged inputs, and hard timeout/output limits.
- **Compares canonical projections across SDKs:** Emits deterministic `LedgerSemanticProjection` (`v1`, default `decode_ledger_meta`) and `OperationSemanticProjection` (`ops-1`, opt-in `decode_ledger_operations`), hashes canonical JSON, and generates schema-validated multi-way comparison reports (`ComparisonReportV2`, `2.0.0`).
- **Persists immutable evidence:** Writes exclusive (`O_EXCL`, `0400`) evidence bundles and deterministic JSON/Markdown reports after pre-persistence sensitive-content scanning (`internal/reportsafety`), then independently re-verifies every bundle read-only.

---

## Implemented Capabilities

| Adapter ID | Language / Runtime | Pinned SDK Dependency | Operations | Verified Projections |
|---|---|---|---|---|
| `go-ingest` | Go `1.25+` (`cmd/go-ingest-adapter`) | `github.com/stellar/go-stellar-sdk v0.9.0` | `decode_ledger_meta`, `decode_ledger_operations` | `v1` (`"1"`), `ops-1` |
| `js-xdr` | Node.js `24.21.0` (`adapters/js-xdr-adapter`) | `@stellar/stellar-sdk@17.4.0` | `decode_ledger_meta`, `decode_ledger_operations` | `v1` (`"1"`), `ops-1` |
| `rust-xdr` | Rust `1.97.1` (`adapters/rust-xdr-adapter`) | `stellar-xdr = "=30.0.0"` | `decode_ledger_meta`, `decode_ledger_operations` | `v1` (`"1"`), `ops-1` |

### Comparison Scopes

- **`decode_ledger_meta` (`v1`, default):** Ledger header metadata, transaction counts, and up to `256` ordered transaction hashes.
- **`decode_ledger_operations` (`ops-1`, opt-in):** Ledger header metadata, complete `tx_set_summary` (`envelope_count`, envelope types, canonical `op_type_counts`, muxed sources), ordered `tx_processing` (up to `32` entries), and ordered `op_result_codes` (up to `200` total operations within `24,576` canonical bytes) with exhaustive canonical enum mappings and no silent truncation.

### Verified Historical Three-Adapter Parity (External Fixtures)

- **Pubnet `v1` (`decode_ledger_meta`):** Protocols `12`, `13`, and `18` (`LedgerCloseMetaV0`: ledgers `29000000`, `30500000`, `38500001`, `38500002`), Protocols `20` and `22` (`LedgerCloseMetaV1`: ledgers `50500000`, `51500017`, `58500000`), and Protocol `30` (`LedgerCloseMetaV2` with `TransactionMetaV4`: ledgers `65695081`, `65695102`).
- **Pubnet `ops-1` (`decode_ledger_operations`):** Ledgers `20000000` (Protocol `10`, `V0`), `25000000` (Protocol `11`, `V0`), and SCP-anchored `50496895` (Protocol `20`, `LedgerCloseMetaV1`, `26` nested `TransactionMetaV3`, `83` operations, `259` field comparisons, `0` discrepancies).
- **Testnet `ops-1` (`decode_ledger_operations`)** *(distinct from Pubnet)*: Ledger `5818357` (Protocol `30`, `LedgerCloseMetaV2`, Operation `25` `EXTEND_FOOTPRINT_TTL`) and Ledger `6059628` (Protocol `30`, `LedgerCloseMetaV2`, Operation `26` `RESTORE_FOOTPRINT`).

---

## Architecture Overview

```mermaid
flowchart TD
    A["Corpus Manifest (JSON) + Local Corpus Root (os.Root)"] --> B["Pre-Parse Safety & Manifest Validation (reportsafety -> corpus)"]
    B --> C["Root-Confined Input Verification (localfile -> VerifiedInput)"]
    C --> D["ProcessRunner (0700 temp dir, 0400 input.xdr, stripped env)"]
    D --> E1["go-ingest (Go SDK v0.9.0)"]
    D --> E2["js-xdr (JS SDK 17.4.0)"]
    D --> E3["rust-xdr (stellar-xdr 30.0.0)"]
    E1 --> F["Typed Assertions + Immutable Evidence Bundles (O_EXCL, 0400)"]
    E2 --> F
    E3 --> F
    F --> G["Multi-Way Comparison (v1 / ops-1 -> ComparisonReportV2 2.0.0)"]
    G --> H["Schema-Validated JSON & Escaped Markdown Reports"]
```

1. **`workbench-worker run` (single adapter):** Validates the corpus manifest (`reportsafety.ValidateJSON` → `corpus.ValidateManifestBytes`), verifies the immutable `LedgerCloseMeta` binary under `--input-root`, executes one allowlisted adapter (`--adapter`), evaluates typed assertions, writes an immutable `<run-id>/` bundle plus `<run-id>.json` and `<run-id>.md` reports, and independently verifies the bundle read-only.
2. **`workbench-worker compare` (multi-way):** Validates the manifest and input once, runs all selected allowlisted adapters (2–8 adapters; default: `go-ingest,js-xdr,rust-xdr`), persists each adapter's independent evidence bundle, compares canonical `v1` or `ops-1` projections deterministically without coercing types or reordering arrays, and writes a schema-validated `ComparisonReportV2` (`schema_version: "2.0.0"`, max 1 MiB) with trusted `comparison_context`.

### Output Layout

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

Existing run bundles and reports are never overwritten (`O_EXCL`, `0400`).

---

## Requirements & Installation

### Toolchains

- **Go:** `1.25` or newer (`go 1.25.0` in `go.mod`)
- **Node.js & npm:** Node.js `24.21.0` (Node 24 LTS) for `js-xdr` and `compare`
- **Rust & Cargo:** Stable `rustc 1.97.1` / `cargo 1.97.1` (`stellar-xdr` crate MSRV `1.87.0`) for `rust-xdr` and `compare`
- **C compiler (`gcc`/`clang`):** Required when running `go test -race`
- **`zstd` and `curl`:** Optional; needed only if retrieving compressed historical ledger archives from AWS Public Blockchain

### Build

```bash
git clone https://github.com/LedgerWorkbench/stellar-integrity-workbench.git
cd stellar-integrity-workbench

mkdir -p bin artifacts
go build -o ./bin/go-ingest-adapter ./cmd/go-ingest-adapter
go build -o ./bin/workbench-worker ./cmd/workbench-worker
(cd adapters/js-xdr-adapter && npm ci)
(cd adapters/rust-xdr-adapter && cargo build --release --locked)
cp adapters/rust-xdr-adapter/target/release/rust-xdr-adapter ./bin/rust-xdr-adapter
```

Verify the built binaries:

```bash
./bin/workbench-worker help
./bin/workbench-worker version
./bin/go-ingest-adapter help
./bin/go-ingest-adapter version
```

---

## First Run: Preparing Input and Running the Worker

Raw historical `.xdr` ledger captures are intentionally **not committed to Git** (`.gitignore` excludes `*.xdr`, `*.xdr.zst`, and `*.xdr.gz`). To perform a first run locally, choose either of these verified paths:

### Option 1: Offline End-to-End Verification (No External Downloads)

Run the self-contained test suite (see [Testing & Validation](#testing--validation)), which generates synthetic `LedgerCloseMeta` V0/V1/V2 inputs and executes `workbench-worker run` and `compare` across `go-ingest`, `js-xdr`, and `rust-xdr` without network access.

### Option 2: Retrieve and Extract an Authentic Pubnet Ledger

Follow the reproducible retrieval and extraction procedure documented in [`docs/validation/ledger-sample-65695102.md`](docs/validation/ledger-sample-65695102.md) (or [`docs/validation/historical-fixture-inventory.md`](docs/validation/historical-fixture-inventory.md) for historical `ops-1` captures):

```bash
# 1. Download and decompress Pubnet ledger 65695102 from AWS Public Blockchain (requires curl and zstd)
curl -fsSL -o FC159281--65695102.xdr.zst \
  https://aws-public-blockchain.s3.amazonaws.com/v1.1/stellar/ledgers/pubnet/FC160BFF--65664000-65727999/FC159281--65695102.xdr.zst
zstd -d -f FC159281--65695102.xdr.zst -o FC159281--65695102.xdr

# 2. Extract standalone LedgerCloseMeta XDR (uses O_EXCL and refuses to overwrite an existing file)
go run ./tools/extract-ledger-meta \
  --input FC159281--65695102.xdr \
  --ledger 65695102 \
  --output lcm_65695102.xdr

# 3. Compute exact byte length and SHA-256 integrity metadata (and optionally inspect XDR features)
wc -c lcm_65695102.xdr
sha256sum lcm_65695102.xdr
go run ./tools/inspect-ledger-features --input lcm_65695102.xdr
```

Place the extracted `.xdr` file under a local corpus root (for example `./corpus/objects/sha256/<digest>`) and author a matching manifest conforming to [`schemas/corpus-manifest.schema.json`](schemas/corpus-manifest.schema.json) as described in [`corpus/README.md`](corpus/README.md) and [`docs/evidence-policy.md`](docs/evidence-policy.md).

---

## CLI Usage

### Single-Adapter Replay (`run`)

```bash
./bin/workbench-worker run \
  --adapter go-ingest \
  --manifest ./corpus/manifests/case.json \
  --input-root ./corpus \
  --input objects/sha256/<digest> \
  --output-dir ./artifacts
```

### Three-Way Cross-SDK Comparison (`compare`, default `v1`)

```bash
./bin/workbench-worker compare \
  --manifest ./corpus/manifests/case.json \
  --input-root ./corpus \
  --input objects/sha256/<digest> \
  --output-dir ./artifacts \
  --json
```

### Operation-Level Cross-SDK Comparison (`compare`, `ops-1`)

```bash
./bin/workbench-worker compare \
  --manifest ./corpus/manifests/case.json \
  --input-root ./corpus \
  --input objects/sha256/<digest> \
  --output-dir ./artifacts \
  --operation decode_ledger_operations \
  --json
```

### CLI Flags

| Flag | Description |
|---|---|
| `--manifest` | Path to local corpus manifest JSON file (max 1 MiB, required) |
| `--input-root` | Trusted local corpus-object root directory (required) |
| `--input` | Canonical corpus-relative object path matching `input.object_path` (required) |
| `--output-dir` | Existing output directory for evidence bundles and reports (required) |
| `--adapter` | Registered adapter ID for `run`: `go-ingest` (default), `js-xdr`, or `rust-xdr` |
| `--adapters` | Comma-separated registered adapter IDs for `compare` (default: `go-ingest,js-xdr,rust-xdr`) |
| `--operation` | Adapter operation: `decode_ledger_meta` (default, `v1`) or `decode_ledger_operations` (`ops-1`) |
| `--json` | Emit a single JSON report (or sanitized JSON error envelope) to `stdout` |
| `--timeout-ms` | Adapter execution timeout in milliseconds (default: `30000`, max: `3600000`) |
| `--max-input-bytes` | Maximum allowed input bytes (default: `67108864` / 64 MiB, max: `1073741824`) |
| `--max-output-bytes` | Maximum allowed adapter stdout bytes (default: `10485760` / 10 MiB, max: `1073741824`) |

### Exit Codes

| Exit Code | Meaning |
|---:|---|
| `0` | Completed run with `pass` (or `match` on `compare`) |
| `1` | Invalid command, missing required flags, or usage error |
| `2` | Invalid manifest, missing/unsafe input, size/SHA-256 mismatch, or unsafe report/manifest content |
| `3` | Adapter unavailable, timeout, process failure, unsupported format/operation, or invalid adapter response |
| `4` | Completed run with `regression` (or `mismatch` on `compare`) |
| `5` | Internal failure, assertion evaluation error, evidence write/verification failure, or report generation failure |
| `6` | Completed run with `inconclusive` outcome |
| `7` | Cancelled run |
| `8` | Completed run with `not_applicable` outcome |

---

## Testing & Validation

Run the full local validation suite (matches [`.github/workflows/core-ci.yml`](.github/workflows/core-ci.yml)):

```bash
(cd adapters/js-xdr-adapter && npm ci && npm run check && npm test)
(cd adapters/rust-xdr-adapter && cargo fmt --check && cargo check --locked && cargo test --locked && cargo build --release --locked)
go mod verify
gofmt -l .
go vet ./...
go build ./...
go test ./... -count=1
go test -race ./... -count=1
```

Ordinary CI and unit/integration tests run offline without network access or external historical binaries. To run the opt-in three-adapter `ops-1` parity test against a locally retrieved qualifying `LedgerCloseMeta` `.xdr` file (`<= 32` `tx_processing`, `<= 200` ops, `<= 24 KiB` canonical JSON):

```bash
WORKBENCH_HISTORICAL_LCM_PATH=/path/to/lcm.xdr \
  go test -v ./cmd/workbench-worker -run '^TestWorker_CompareOps1_HistoricalFixtureFromEnv$' -count=1
```

---

## Repository Layout

```text
.
├── cmd/
│   ├── workbench-worker/        # Main CLI worker (run, compare, version, help)
│   └── go-ingest-adapter/       # Go XDR adapter binary (Protocol v1)
├── adapters/
│   ├── js-xdr-adapter/          # Node.js 24 adapter (@stellar/stellar-sdk@17.4.0)
│   └── rust-xdr-adapter/        # Rust adapter (stellar-xdr = "=30.0.0")
├── internal/
│   ├── adapter/                 # Protocol v1, registry, ProcessRunner, v1 & ops-1 projections
│   ├── assertion/               # Typed assertion engine
│   ├── corpus/                  # Corpus manifest validation and canonical paths
│   ├── domain/                  # Core domain types (RunState, RunOutcome, Case, Run)
│   ├── evidence/                # Immutable bundle writer/verifier, multi-way comparison v1/v2
│   ├── reporting/               # Deterministic JSON & Markdown renderers
│   ├── reportsafety/            # Defense-in-depth sensitive-content scanner
│   └── source/localfile/        # Go 1.25 os.Root confined local file loader
├── schemas/                     # Embedded JSON Schema Draft 2020-12 definitions
├── tools/
│   ├── extract-ledger-meta/     # Safe extractor for LedgerCloseMeta XDR batches
│   └── inspect-ledger-features/ # Direct XDR feature & TransactionMeta inspector
├── corpus/                      # Corpus submission and review guide
├── docs/                        # mdBook source: architecture, ADRs, policies, validation records
├── book.toml                    # mdBook configuration for published documentation
└── .github/workflows/           # Core Engine CI and mdBook GitHub Pages workflows
```

---

## Documentation

- **Published Documentation Book:** [https://ledgerworkbench.github.io/stellar-integrity-workbench/](https://ledgerworkbench.github.io/stellar-integrity-workbench/) — Browse the complete architecture specifications, Adapter Process Protocol v1, `ops-1` contract, Architecture Decision Records (`ADR-001`–`ADR-003`), evidence/input verification policies, historical validation records, and governance audit.
- **Repository Root References:**
  - [`ARCHITECTURE.md`](ARCHITECTURE.md) — High-level system pipeline, components, and trust boundaries
  - [`SECURITY.md`](SECURITY.md) — Threat model, implemented protections, isolation limits, and responsible disclosure
  - [`CONTRIBUTING.md`](CONTRIBUTING.md) — Development setup, required local validation, and corpus contribution rules
  - [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md) — Community standards and enforcement guidelines
  - [`corpus/README.md`](corpus/README.md) — Corpus manifest authoring, validation, and review criteria
  - [`CHANGELOG.md`](CHANGELOG.md) — Chronological summary of merged milestones and changes

---

## Security Model & Boundaries

- **No independent security audit:** Stellar Integrity Workbench has **not** undergone an independent security audit and is not hardened for untrusted multi-tenant execution.
- **Implemented local controls:** Go 1.25 `os.Root` path confinement, non-blocking regular-file checks, allowlisted adapter execution without shell invocation, stripped subprocess environments (including `NODE_OPTIONS`/`LD_PRELOAD`), `O_EXCL` `0400` immutable evidence bundles, sanitized CLI logs, and pre-parse/pre-persistence pattern scanning in `internal/reportsafety` (defense in depth, not exhaustive secret detection).
- **Subprocess isolation limits:** `ProcessRunner` does **not** enforce OS containers, memory cgroups/`RLIMIT_AS`, Linux network namespaces, or guaranteed grandchild process-tree reaping. See [`SECURITY.md`](SECURITY.md) for details and responsible disclosure instructions.

---

## Known Limitations

- **Local-only execution:** Remote manifest/input fetching, remote object storage, digital signatures, web UIs, and hosted services are not implemented.
- **External historical fixtures:** Raw historical Pubnet and Testnet `.xdr` captures are intentionally kept external to Git; ordinary CI runs self-contained unit, conformance, and synthetic end-to-end tests offline.
- **Owner-approved `TransactionMetaV0`/`V1` complete-LCM waiver:** Authentic complete-`LedgerCloseMeta` `TransactionMetaV0` and `V1` coverage is waived by explicit owner decision (`2026-12-09`) because no released Stellar Core version emitted complete `LedgerCloseMeta` with those nested variants; synthetic `V0`/`V1` tests remain in place, and per-transaction `V0`/`V1` testing is deferred (see [`docs/validation/unit7-scope-decision.md`](docs/validation/unit7-scope-decision.md)).
- **Pubnet vs. Testnet scope:** Operations `25` (`EXTEND_FOOTPRINT_TTL`) and `26` (`RESTORE_FOOTPRINT`) are verified on authentic **Testnet** captures (`5818357`, `6059628`), while Protocol `10`/`11`/`20`/`30` parity (including `TransactionMetaV3` on ledger `50496895`) is verified on authentic **Pubnet** captures.
- **Passphrase-free boundary:** Adapter Process Protocol v1 does not supply a `network_passphrase`, so `ops-1` does not correlate `tx_set` envelopes to `tx_processing` entries by transaction hash.

---

## Contributing

Contributions must preserve provenance integrity, deterministic verification, and all security boundaries. Read [`CONTRIBUTING.md`](CONTRIBUTING.md), [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md), [`docs/evidence-policy.md`](docs/evidence-policy.md), and [`SECURITY.md`](SECURITY.md) before opening a pull request.

---

## License

Licensed under the **Apache License, Version 2.0** ([`LICENSE`](LICENSE)). Third-party dependencies retain their own respective licenses.
