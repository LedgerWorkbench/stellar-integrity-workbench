# Project Status: Stellar Integrity Workbench

**Repository:** `LedgerWorkbench/stellar-integrity-workbench`
**Active Feature Branch:** `feat/phase9-operation-conformance`
**Main Baseline (Phase 8 Merged):** `39cb8a36f45d53ee0ee7140e479a688a4ed7c0b2`
**Phase 6 Baseline (`feat/core-engine-foundation`):** `620d8f3c0a627f693060d97a523cc27575ef5c6a` (unchanged)
**Phase 7 Baseline (`feat/js-adapter-conformance`):** `41d59c8d497de65ef502a98fd34c2d4c65c9c628` (unchanged)
**Phase 8 Baseline (`feat/phase8-rust-xdr-conformance`):** merged to `main` at `39cb8a36f45d53ee0ee7140e479a688a4ed7c0b2`

## 1. Completed Phases and Implementation Units

### Phase 6: Core Engine Foundation (`feat/core-engine-foundation`, `620d8f3`)
- Corpus manifest schema (`1.0.0`), root-confined `localfile.Store`, Adapter Process Protocol v1, `go-ingest-adapter` (`github.com/stellar/go-stellar-sdk v0.9.0`), typed assertion engine, immutable `O_EXCL` `0400` evidence bundles, JSON/Markdown reporting, pre-persistence `reportsafety`, `workbench-worker` CLI, and GitHub Actions CI.

### Phase 7: Independent JavaScript SDK Integration (`feat/js-adapter-conformance`, `41d59c8`)
- ADR-001, shared `LedgerSemanticProjection` v1 contract and canonical SHA-256 hashing, `adapters/js-xdr-adapter` (`@stellar/stellar-sdk@17.4.0` on Node.js `24.21.0`), `ProcessRunner` fixed-arg execution, two-way `comparison-report.schema.json` (`1.0.0`), `workbench-worker compare`, and authentic Pubnet ledger `65695102` two-way verification.

### Phase 8: Independent Rust XDR Adapter & Multi-Way Conformance (`feat/phase8-rust-xdr-conformance`)
- **Unit 0 (`e9bd064`):** Accepted ADR-002 ([`docs/architecture/adr-002-rust-xdr-conformance.md`](docs/architecture/adr-002-rust-xdr-conformance.md)).
- **Unit 1 (`71c3a83`):** Verified stable `rustc 1.97.1` / `cargo 1.97.1` compatibility with `stellar-xdr = "=30.0.0"` (`rust-version = "1.87.0"`), explicit `Limits`, trailing-byte rejection, and committed `Cargo.lock`.
- **Units 2–4 (`0556352`, `84e059c`, `a4925ae`):** Independent Rust XDR adapter (`adapters/rust-xdr-adapter`) implementing Protocol v1, `LedgerCloseMeta` V0/V1/V2 decoding (`Limits { depth: 500, len }`), and `LedgerSemanticProjection` v1.
- **Unit 5 (`91e36a0`):** Registered `rust-xdr` in `internal/adapter.NewProductionRegistry` with `ProcessRunner` integration tests.
- **Units 6–7 (`06f9905`, `e870bfc`):** Added `schemas/comparison-report-v2.schema.json` (`2.0.0`), adapter-neutral `CompareProjectionsMulti` (2–8 allowlisted adapters, disagreement groups), `WriteComparisonReportV2`, and `schema_version`-dispatched `VerifyComparisonReport` (`1.0.0` & `2.0.0`).
- **Unit 8 (`007cf81`):** Updated `workbench-worker compare` to default to all registered adapters (`go-ingest,js-xdr,rust-xdr`) with optional `--adapters` selection and 3-way synthetic V0/V1/V2, discrepancy, partial-failure, and `NODE_OPTIONS` tests.
- **Unit 9 (`fd2d115`):** Verified three-way parity on authentic Pubnet ledger `65695102`.
- **Unit 10 (`0c6c59c`, docs):** Updated `.github/workflows/core-ci.yml` with pinned `dtolnay/rust-toolchain` (`1.97.1`), updated documentation, and ran clean-clone verification.

## 2. Relevant Phase 8 Commit SHAs

| Commit | Summary |
|---|---|
| `e9bd064` | `docs(phase8): accept ADR-002 for Rust XDR adapter and multi-way conformance` |
| `71c3a83` | `build(rust-adapter): validate Rust 1.97.1 toolchain and pin stellar-xdr 30.0.0` |
| `0556352` | `feat(rust-adapter): implement protocol v1` |
| `84e059c` | `feat(rust-adapter): decode LedgerCloseMeta V0/V1/V2 and emit projection v1` |
| `a4925ae` | `fix(rust-adapter): omit non-schema level field from diagnostics` |
| `91e36a0` | `feat(adapter): register rust-xdr in production registry` |
| `06f9905` | `feat(schemas): add comparison-report v2.0.0 schema` |
| `e870bfc` | `feat(evidence): implement multi-way comparison and v1/v2 verifier` |
| `007cf81` | `feat(worker): integrate rust-xdr and multi-way comparison` |
| `fd2d115` | `test(conformance): verify three-way ledger 65695102 parity` |
| `0c6c59c` | `ci: verify Rust XDR adapter and three-way conformance` |
| `7dbdf3b` | `test(adapter): use 30s timeout for Node.js cold start under race detector` |

### Add this verification record

**Current-head GitHub Actions verification**

- Workflow: Core Engine CI, run #12.
- Commit: `7dbdf3bdb0bbd9c826652942cd3bc5cc242eaf2c`.
- Runner: Ubuntu 24.04.
- Result: SUCCESS.
- JavaScript adapter checks and tests: passed.
- Rust formatting, checks, tests and release build: passed.
- Go module verification, formatting, vet and build: passed.
- Go unit and integration tests: passed.
- `go test -race ./... -count=1`: passed.
- All 13 verification steps completed successfully.

The earlier manual clean-clone attempt's original logs are unavailable. The successful current-head GitHub Actions run provides fresh-checkout verification after the timeout adjustment.

### Phase 8 closure status

Phase 8 implementation and current-head CI verification are complete. The remaining task is governance review and merge approval. Phase 9 must not begin implementation until its architecture decision, ADR-003, has been reviewed and accepted.

## 3. Verification Results

- **Local Unit 8/9 & Rust checks:**
  - `adapters/rust-xdr-adapter`: `cargo fmt --check`, `cargo check --locked`, `cargo test --locked` (`5/5` passed), `cargo build --release --locked` passed.
  - `go test ./internal/adapter/... -count=1`: passed.
  - `go test ./internal/evidence/... -count=1`: passed.
  - `go test ./cmd/workbench-worker/... -count=1`: passed (`78.030s`).
- **Clean-clone verification & GitHub Actions CI:** Executed in Unit 10 below.

## 4. Authentic Sample Verification Status (Pubnet Ledger 65695102)

- **Status:** **VERIFIED (`match`, exit code `0`, `0` discrepancies)**
- **Input Integrity:** `1,653,776` bytes; SHA-256 `0316872e732b0e341f69f92af0c589a1432309b6c4ef19860ee16423f738e9a3` (exact match).
- **Three-Way Comparison (`workbench-worker compare`, `cmp_28486388ead51cf5422aa0d364a0e9a7`, `schema_version: "2.0.0"`):**
  - `go-ingest` (`v0.9.0`, `run_cd0f21a54686f6c16f8dac38321d57a5`): `completed`, `pass`, `projection_sha256`: `6bda26f190b207f033a7023de7b79c9b36f4a0e8d21dd6c9ce93c85b33b5cc5c`.
  - `js-xdr` (`17.4.0`, `run_6f12a890e1ecc0fddf40a1c933686e1f`): `completed`, `pass`, `projection_sha256`: `6bda26f190b207f033a7023de7b79c9b36f4a0e8d21dd6c9ce93c85b33b5cc5c`.
  - `rust-xdr` (`30.0.0`, `run_6f2d03a688e646b68e376a954f69eada`): `completed`, `pass`, `projection_sha256`: `6bda26f190b207f033a7023de7b79c9b36f4a0e8d21dd6c9ce93c85b33b5cc5c`.
  - `233` exact field comparisons (`12` header/ledger/tx summary fields + `221` ordered transaction hashes, `hashes_truncated: false`), `0` discrepancies.

## 5. Remaining Limitations

- Local-only execution; remote manifest/input fetching, remote object storage, and digital signatures are not implemented.
- Cross-SDK comparison covers `LedgerSemanticProjection` v1 fields only; non-projected raw XDR fields are outside v1 scope.
- `ProcessRunner` provides bounded subprocess isolation, not full OS container, memory cgroup, or network-namespace isolation.
- Pattern-based sensitive-content detection in `internal/reportsafety` is defense in depth, not exhaustive secret detection.
- No independent security audit has been performed.

## 6. Exact Next Implementation Task

- **Phase 9 Unit 0 (Completed):** ADR-003 acceptance confirmed on PR #2 (`docs/adr-003-historical-operation-conformance`, `69114e8` / `7496f13`, `Core Engine CI` run `46989282228` `success`, PR #2 `open` awaiting merge); `feat/phase9-operation-conformance` established from verified `main` baseline `39cb8a36f45d53ee0ee7140e479a688a4ed7c0b2`.
- **Outstanding Empirical Obligations:**
  1. **Unit 1:** Historical XDR fixture inventory, retrieval, direct feature verification, three-SDK decoding, provenance, integrity, and licensing.
  2. **Unit 2:** `OperationSemanticProjection` (`ops-1`) contract, exhaustive canonical enum mappings, schema, request-schema extension, and serialized projection / `ComparisonReportV2` size measurements (including worst-case 8-adapter mismatch cases against the `1 MiB` report limit).
- **Exact Next Task:** **Phase 9 Unit 1 — Historical fixture inventory, retrieval and direct XDR feature verification.** (Wait for authorization before executing Unit 1.)
