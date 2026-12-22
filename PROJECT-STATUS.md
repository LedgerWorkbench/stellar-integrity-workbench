# Project Status: Stellar Integrity Workbench

**Repository:** `LedgerWorkbench/stellar-integrity-workbench`

## Post-Release Status (2026-12-22)

**Release:** `v0.1.0` — published 2026-12-22 ([GitHub Release](https://github.com/LedgerWorkbench/stellar-integrity-workbench/releases/tag/v0.1.0))
**Current `main` HEAD:** `5635e1476c52de2fd0d15f47ee428f53d04d1298` (PR #38 merged 2026-12-22)
**Tag:** `v0.1.0` (annotated `ed631bb` → `7731805`, PR #35 merge commit; the release tag remains unchanged)
**Post-merge CI:** Core Engine CI run #104 (`51137710846`) on `5635e14` — `completed / success`; the required `Go Core Verification` job, including the authentic Testnet demo step, passed. Documentation (mdBook) run #14 (`51137710924`) on the same commit — `completed / success`.
**Testnet demo evidence:** PR #38 candidate commit `fa06aa6`, Core Engine CI run #103 (`51136230043`) — `completed / success`; demo outcome `match`, 158 field comparisons, 0 discrepancies on Testnet ledger 5818357. The post-merge run #104 then passed the same required demo step on current `main`.
**Scope:** The demo is read-only. It downloads authentic Stellar Testnet ledger data and compares local SDK projections; it does not deploy a project contract or submit transactions.

### Post-release PRs

| PR | Title | Merge SHA |
|---|---|---|
| #35 | docs: update readiness assessment and changelog for v0.1.0 release | `7731805` |
| #36 | feat: add one-command Testnet cross-SDK demonstration | `83e6e1a` |
| #37 | docs: post-release readiness reconciliation | `92d7218` |
| #38 | fix(demo): make Testnet verification portable and enforce it in CI | `5635e14` |

### Current readiness assessment

See [`docs/governance/readiness-assessment-2026-12-22.md`](docs/governance/readiness-assessment-2026-12-22.md) for the current assessment at `5635e14`, including post-merge CI evidence, security scan results, and the read-only Testnet demo scope.

---

> **Historical development record below.** The following sections document the implementation phases and are preserved as a dated record. The header baselines below reflect the state at the time each section was last updated.

**Historical `main` HEAD at prior status update's base:** `1e4700563821d2067e040a84d1f30d19a43c3132` (PR #31 merged 2026-12-11; PR #30 merge commit: `570ba5f9db86065c94f903402bbc4edeb11c3be3`; PR #29 merge commit: `cf9cd2f`; Core Engine CI run `48795557666` `completed / success`)
**Phase 9 Integration Baseline (`main`, PR #4 Merged):** `ccbd60eb91f2f70017a5044b2f464e08455bef43`
**Phase 6 Baseline (`feat/core-engine-foundation`):** `620d8f3c0a627f693060d97a523cc27575ef5c6a` (unchanged)
**Phase 7 Baseline (`feat/js-adapter-conformance`):** `41d59c8d497de65ef502a98fd34c2d4c65c9c628` (unchanged)
**Phase 8 Baseline (`feat/phase8-rust-xdr-conformance`):** merged to `main` at `39cb8a36f45d53ee0ee7140e479a688a4ed7c0b2`
**Phase 9 Baseline (`feat/phase9-operation-conformance`):** ADR-003 (PR #2) merged to `main` at `819f596b5af23253417b931457ae2efd18e2c165`; Phase 9 Units 0–8 (PR #4) merged to `main` at `ccbd60eb91f2f70017a5044b2f464e08455bef43`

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

## 6. Phase 9 Progress & Exact Next Implementation Task

- **Phase 9 Unit 0 (`b98cd71`):** ADR-003 acceptance confirmed on PR #2 (`docs/adr-003-historical-operation-conformance`, `69114e8` / `7496f13`, `Core Engine CI` run `46989282228` `success`); `feat/phase9-operation-conformance` established from verified `main` baseline `39cb8a36f45d53ee0ee7140e479a688a4ed7c0b2`.
- **Phase 9 Unit 1 (`cc7bb1d`):** Added `tools/inspect-ledger-features` (`main_test.go`) and `docs/validation/historical-fixture-inventory.md`; verified 9 Pubnet ledgers (`29000000`..`65695102`) across all 3 pinned SDKs with `go test ./tools/inspect-ledger-features/...` passing.
  - **Carried Unit 1 Evidence Gaps:** (a) All nine inspected `aws-public-blockchain` `v1.1` ledgers (`29000000`..`65695102`) carry `TransactionMetaV4`; historical `TransactionMetaV0`/`V1`/`V3` are absent from those normalized captures. (b) Operation types 25 (`EXTEND_FOOTPRINT_TTL`) and 26 (`RESTORE_FOOTPRINT`) remain unverified in authentic Pubnet XDR fixtures. The Stellar Horizon documentation examples are illustrative only; the candidate transaction hash shown there returned HTTP 404 from the user's direct Pubnet lookup.
- **Phase 9 Unit 2 (Completed):**
  - Defined `OperationSemanticProjection` (`ops-1`) contract, exhaustive canonical enum mappings (`OperationType` 0..26, `OperationResultCode` -6..0, `OperationResultTr` 0..26, `TransactionResultCode` -18..1), and fee-bump invariants in [`internal/adapter/op_enums.go`](internal/adapter/op_enums.go) and [`internal/adapter/op_projection.go`](internal/adapter/op_projection.go).
  - Added strict JSON Schema [`schemas/operation-semantic-projection.schema.json`](schemas/operation-semantic-projection.schema.json) (embedded in [`schemas/schemas.go`](schemas/schemas.go)), extended [`schemas/adapter-request.schema.json`](schemas/adapter-request.schema.json) and [`internal/adapter/protocol.go`](internal/adapter/protocol.go) to accept `decode_ledger_operations` (preserving `schema_version: "1"` and `decode_ledger_meta`), and documented [`docs/architecture/operation-projection-ops1.md`](docs/architecture/operation-projection-ops1.md).
  - **Empirical Resource Budget Results (`internal/evidence/op_budget_test.go`, schema-validated via `DecodeAndValidateComparisonReportV2`):** Full-leaf comparison across all `ops-1` fields (`projection_version`, `xdr_type`, `outer_variant`, `ledger`, `tx_set_summary`, all `27` `op_type_counts`, all `6` `tx_processing[i]` fields, and all `op_result_codes[j]`) showed that `32` txs / `256` ops under 8-way worst-case mismatch (`450` diffs) reached `1,074,646` B (`> 1 MiB`). Calibrated final ceilings to `MaxProjectedOperationTxs = 32`, `MaxProjectedOperationsTotal = 200`, and `MaxOperationProjectionBytes = 24576` (`24 KiB`, enforced in `ParseOperationSemanticProjection`, `ValidateOperationSemanticProjection`, and `CanonicalOperationProjectionJSON`), yielding `121,898` B (3-way match), `221,796` B (8-way match), and `897,938` B (8-way worst-case mismatch, `32` txs, `192` ops, `386` diffs) / `804,342` B (`20` txs, `200` ops, `334` diffs) — all passing `comparison-report-v2.schema.json` within `1,048,576` B (`1 MiB`). (Note: `buildFaithfulOpsComparisonReportV2` models the `ComparisonReportV2` contract; production `ops-1` comparison integration belongs to Unit 6.)
- **Phase 9 Unit 3 (`dd44ed3`, `68c65a9` + final boundary fix):**
  - Implemented `decode_ledger_operations` (`ops-1`) in `go-ingest` ([`internal/adapter/goingest/op_projection.go`](internal/adapter/goingest/op_projection.go), [`internal/adapter/goingest/errors.go`](internal/adapter/goingest/errors.go), [`cmd/go-ingest-adapter/main.go`](cmd/go-ingest-adapter/main.go), [`internal/adapter/registry.go`](internal/adapter/registry.go)), reusing Unit 2 canonical enum mappings, fee-bump `InnerResultPair` rules, independent `op_meta_count` across `TransactionMeta` `V0`–`V4`, `tx_processing` application-order preservation, and `ErrProjectionLimitExceeded` (`projection_limit_exceeded` without silent truncation).
  - **Resource-boundary corrections:** Replaced `collectGeneralizedEnvelopes` slice allocation with zero-allocation `countTxSetEnvelopesBounded` and `forEachTxSetEnvelope` traversal; bounded `buildTxProcessingEntries` via `txProcessingLen` before allocating `entries` (removing intermediate `items` slice); replaced mutable global hook with `opProjectionObserver` parameter in `buildOperationProjectionWithObserver`.
  - Added Unit 3 tests in [`internal/adapter/goingest/op_projection_test.go`](internal/adapter/goingest/op_projection_test.go), [`internal/adapter/goingest/op_boundary_test.go`](internal/adapter/goingest/op_boundary_test.go) (V0/V1/V2 `32` accepted / `33` rejected before `TxSet` summary traversal and `TxProcessing` projection), and [`cmd/go-ingest-adapter/op_main_test.go`](cmd/go-ingest-adapter/op_main_test.go); `gofmt`, `go vet ./...`, `go test -v ./internal/adapter/goingest/... ./cmd/go-ingest-adapter/... -count=1`, and `go test -race ./... -count=1` all passed.
  - **Known Limitations:** `rust-xdr` still supports `decode_ledger_meta` only (Unit 5); `ops-1` multi-way comparison belongs to Unit 6.
- **Phase 9 Unit 4 (`3775615` + resource-boundary correction `0752089` — independently reviewed and accepted):**
  - Implemented `decode_ledger_operations` (`ops-1`) in `js-xdr` ([`adapters/js-xdr-adapter/src/op_enums.js`](adapters/js-xdr-adapter/src/op_enums.js), [`adapters/js-xdr-adapter/src/op_projection.js`](adapters/js-xdr-adapter/src/op_projection.js), [`adapters/js-xdr-adapter/src/protocol.js`](adapters/js-xdr-adapter/src/protocol.js), [`adapters/js-xdr-adapter/src/index.js`](adapters/js-xdr-adapter/src/index.js), [`adapters/js-xdr-adapter/README.md`](adapters/js-xdr-adapter/README.md)) and added `OperationDecodeLedgerOperations` to `AdapterIDJSXDR` in [`internal/adapter/registry.go`](internal/adapter/registry.go), preserving `decode_ledger_meta` and Protocol v1 unchanged.
  - **Resource-boundary correction (`0752089`):** Refactored `buildTxProcessingEntries` in [`adapters/js-xdr-adapter/src/op_projection.js`](adapters/js-xdr-adapter/src/op_projection.js) into a bounded two-pass process (`inspectTxProcessingItem` preflight followed by `projectInspectedTxProcessingItem`) so cumulative `op_result_codes` exceeding `MaxProjectedOperationsTotal` (`200`) are rejected with `projection_limit_exceeded` before mapping operation-result codes or constructing projected result arrays (covering ordinary `txSuccess`/`txFailed`, fee-bump `txFEE_BUMP_INNER_SUCCESS`/`txFEE_BUMP_INNER_FAILED`, and non-op-result codes).
  - Added Unit 4 JS tests ([`adapters/js-xdr-adapter/test/op_projection.test.js`](adapters/js-xdr-adapter/test/op_projection.test.js)) covering all 27 `OperationType`s, 7 `OperationResultCode`s, 27 `OperationResultTr` arms, 20 `TransactionResultCode`s, `LedgerCloseMeta` V0/V1/V2, `TransactionMeta` V0–V4, fee-bump invariants, and early preflight rejection for `32`/`33`-tx, `200`/`201`-op, and `24576`-byte bounds; added Go/JS cross-implementation `ops-1` conformance tests ([`internal/adapter/goingest/op_js_conformance_test.go`](internal/adapter/goingest/op_js_conformance_test.go)) verifying byte-for-byte identical canonical JSON between `go-ingest` and `js-xdr`.
  - **Verification:** `npm ci && npm run check && npm test` (`11/11` passed), `go test ./internal/adapter/goingest/... -count=1` (passed), `go test ./... -count=1` (all packages passed), `go vet ./...` (passed), and `git diff --check` (passed).
  - **Remaining Limitations:** `ops-1` multi-way comparison belongs to Unit 6; Unit 1 historical fixture gaps remain unresolved for Unit 7.
- **Phase 9 Unit 5 (`632a80513e2d43ca29837cbda2bbba8ae6cec8c9`, unsigned — independently reviewed and accepted):**
  - Implemented `decode_ledger_operations` (`ops-1`) in `rust-xdr` ([`adapters/rust-xdr-adapter/src/op_enums.rs`](adapters/rust-xdr-adapter/src/op_enums.rs), [`adapters/rust-xdr-adapter/src/op_projection.rs`](adapters/rust-xdr-adapter/src/op_projection.rs), [`adapters/rust-xdr-adapter/src/protocol.rs`](adapters/rust-xdr-adapter/src/protocol.rs), [`adapters/rust-xdr-adapter/src/main.rs`](adapters/rust-xdr-adapter/src/main.rs), [`adapters/rust-xdr-adapter/README.md`](adapters/rust-xdr-adapter/README.md)) and added `OperationDecodeLedgerOperations` to `AdapterIDRustXDR` in [`internal/adapter/registry.go`](internal/adapter/registry.go), preserving `decode_ledger_meta` and Protocol v1 unchanged.
  - Enforced Unit 2 resource boundaries without silent truncation (`MaxProjectedOperationTxs = 32`, `MaxProjectedOperationsTotal = 200`, `MaxOperationProjectionBytes = 24576`), including zero-allocation bounded `tx_set` envelope counting before summary traversal, `tx_processing` length check before allocation, bounded two-pass `op_result_codes` preflight before result mapping/allocation, and `24 KiB` serialized size enforcement.
  - Added Rust unit tests in [`adapters/rust-xdr-adapter/src/op_projection.rs`](adapters/rust-xdr-adapter/src/op_projection.rs) and Go/Rust cross-implementation `ops-1` conformance tests in [`internal/adapter/goingest/op_rust_conformance_test.go`](internal/adapter/goingest/op_rust_conformance_test.go) verifying byte-for-byte identical canonical JSON between `go-ingest` and `rust-xdr` across `V0`, `V1`, and `V2` fixtures.
  - **Locally Reported Verification Results (not GitHub Actions CI):**
    - `cargo fmt --check`: passed.
    - `cargo check --locked`: passed (`0` warnings).
    - `cargo test --locked`: passed (`9/9` passed).
    - `cargo build --release --locked`: passed.
    - `go test -v ./internal/adapter/goingest -run TestGoAndRustXDROperationProjectionConformance -count=1`: passed (`3/3` subtests passed).
    - `go test ./internal/adapter/... -count=1`: passed.
    - `go test ./... -count=1`: passed across all Go packages.
    - `go vet ./...`: passed.
    - `git diff --check`: passed.
  - **CI Status:** No GitHub Actions push run or status checks were observed for commit `632a80513e2d43ca29837cbda2bbba8ae6cec8c9`.
  - **Remaining Limitations:** `ops-1` multi-way comparison belongs to Unit 6; carried Unit 1 historical fixture gaps (`TransactionMetaV0`/`V1`/`V3` absent in inspected `aws-public-blockchain` `v1.1` archive ledgers; `EXTEND_FOOTPRINT_TTL` and `RESTORE_FOOTPRINT` not yet observed in Pubnet samples) remain unresolved Phase 9 Unit 7 work.
- **Phase 9 Unit 6 (`21dae59daf0c80a23ccad0a9096c8a0378ae9314`, `e7fe3580fa98dc29cb71dc7150cd4c62a9d241ff`, final correction `bd89997eab2427761ed0a00ab4e4ec60fd580296` — independently reviewed and accepted on 2026-12-03):**
  - Implemented typed multi-way `ops-1` comparison (`CompareOperationProjectionsMulti`, `AdapterOperationProjectionInput`) in [`internal/evidence/op_compare_v2.go`](internal/evidence/op_compare_v2.go), comparing every `OperationSemanticProjection` field (`projection_version`, `xdr_type`, `outer_variant`, `ledger`, `tx_set_summary`, sorted `op_type_counts` keys, ordered `tx_processing` entries, and ordered `op_result_codes`) without sorting or type coercion, preserving `schema_version: "2.0.0"`, `ComparisonReportV2` strict schema validation, 2–8 adapter bounds, and `1 MiB` report ceiling.
  - **Independent review corrections:** Added machine-readable `comparison_context` (`operation`, `projection_version`) to [`schemas/comparison-report-v2.schema.json`](schemas/comparison-report-v2.schema.json) and [`internal/evidence/compare_v2.go`](internal/evidence/compare_v2.go) (`ComparisonContext`, `validateComparisonContext`, Markdown rendering), enforced non-nil `ComparisonContext` in `WriteComparisonReportV2` while preserving `DecodeAndValidateComparisonReportV2` compatibility for historical `v2.0.0` reports without `comparison_context`, and populated `ComparisonContext` from trusted `cfg.Operation` in [`cmd/workbench-worker/worker.go`](cmd/workbench-worker/worker.go) across match, mismatch, inconclusive, partial-failure, and failed comparisons.
  - Added `OperationProjectionFromShared` in [`internal/assertion/engine.go`](internal/assertion/engine.go) and `BuildInput.Operation` dispatch in [`internal/evidence/bundle.go`](internal/evidence/bundle.go) so `ops-1` run bundles are strictly validated and verified.
  - Integrated `--operation` (`decode_ledger_meta` default, `decode_ledger_operations` explicit) into `run` and `compare` in [`cmd/workbench-worker/main.go`](cmd/workbench-worker/main.go) and [`cmd/workbench-worker/worker.go`](cmd/workbench-worker/worker.go), preserving v1 default behavior and disallowing silent fallback.
  - Added multi-way `ops-1` and `comparison_context` schema/validation tests in [`internal/evidence/op_compare_v2_test.go`](internal/evidence/op_compare_v2_test.go) and 3-way Go/JS/Rust conformance & worker integration tests across `V0`, `V1`, and `V2` (plus `decode_ledger_meta` regression and partial-failure context retention) in [`cmd/workbench-worker/op_compare_test.go`](cmd/workbench-worker/op_compare_test.go).
  - **Locally Reported Verification Results (not GitHub Actions CI):**
    - `cd adapters/js-xdr-adapter && npm run check && npm test`: passed (`11/11`).
    - `cd adapters/rust-xdr-adapter && cargo fmt --check && cargo check --locked && cargo test --locked`: passed (`9/9`).
    - `go test -race ./... -count=1`: passed across all Go packages (`cmd/go-ingest-adapter`, `cmd/workbench-worker`, `internal/adapter`, `internal/adapter/goingest`, `internal/assertion`, `internal/corpus`, `internal/domain`, `internal/evidence`, `internal/reporting`, `internal/reportsafety`, `internal/source/localfile`, `tools/extract-ledger-meta`, `tools/inspect-ledger-features`).
    - `go vet ./...` and `git diff --check`: passed.
  - **Independent Review:** Accepted on 2026-12-03 after live source and commit review at branch HEAD `bd89997eab2427761ed0a00ab4e4ec60fd580296`. Review confirmed trusted `comparison_context` propagation, non-nil context enforcement on writes, legacy report compatibility, strict schema validation, worker handling for all comparison outcomes, and operation/version pairing. No implementation blocker was found.
  - **Locally Reported Verification Results (not independently rerun by the reviewer):** JS `npm run check && npm test` (11/11); Rust `cargo fmt --check`, `cargo check --locked`, `cargo test --locked` (9/9); Go `go test -race ./... -count=1`; `go vet ./...`; `git diff --check`.
  - **CI Status:** No GitHub Actions push run or status checks were observed for Unit 6 commits on this branch. Do not treat local results as CI evidence.
  - **Remaining Limitations:** Historical three-way `ops-1` parity and authentic fixture gaps remain Unit 7 work. Stellar Horizon documentation illustrates operation types 25 (`EXTEND_FOOTPRINT_TTL`) and 26 (`RESTORE_FOOTPRINT`) but does not prove an on-chain occurrence; the candidate hash in those examples returned HTTP 404 from the user's direct Pubnet Horizon lookup. The nine inspected AWS normalized archive captures still do not provide `TransactionMetaV0`, `V1`, or `V3` samples.


### Unit 7 retrieval research note (2026-12-03)
- **Additional archive research:** Stellar Core history archives store transaction sets separately from ledger metadata, under `transactions/` checkpoint streams; each stream contains framed XDR objects rather than one standalone transaction XDR file. This is a distinct source from the normalized AWS `v1.1/stellar/ledgers/pubnet` `LedgerCloseMeta` captures. Stellar's official analytics dataset also exposes `history_transactions`, `history_operations`, and `history_ledgers` in BigQuery and can be queried by transaction hash, but external users pay their own BigQuery query costs. References: Stellar Core archive layout (`https://github.com/stellar/stellar-core/blob/master/docs/integration.md`); SDF analytics dataset announcement (`https://stellar.org/blog/developers/try-our-new-analytics-dataset`); Stellar XDR history stream framing overview (`https://stellar.stackexchange.com/questions/576/how-can-i-unpack-stellars-xdr-history-files`).
- **Current retrieval lead:** First query a historical transaction index by exact hash to establish whether the candidate is a real Pubnet transaction and, if so, its ledger sequence. Only then retrieve the checkpoint transaction/result streams and complete ledger-close metadata. No candidate hash, transaction occurrence, or fixture is accepted without a matching indexed record and direct XDR verification.

- **Correction after user Horizon test:** `curl -fsS https://horizon.stellar.org/transactions/1768d762bedf3129a00ec095d1aaed4c378dc3f55250758ed5008992b303303b` returned HTTP 404 (`curl: (22) ... 404`). Reclassified the Stellar docs' operation 25/26 payloads as illustrative examples only, not occurrence evidence. The sample operation ID is inconsistent with its displayed timestamp under Horizon's TOID layout; paging tokens are opaque and must not be used as a ledger locator. The candidate hash/token must not be used as a historical fixture locator.

- Stellar's official RPC/data-lake integration extends historical access for `getLedgers`, not `getTransaction`. The historical `getLedgers` response includes `metadataXdr`, a base64-encoded complete `LedgerCloseMeta`; other RPC endpoints, including `getTransaction`, remain subject to the node's local history-retention window. Sources: Stellar Development Foundation, “RPC: now with infinite scroll” (`https://stellar.org/blog/developers/rpc-now-with-infinite-scroll`); Stellar RPC `getLedgers` API documentation (`https://docs.infura.io/reference/stellar/json-rpc-methods/getledgers/`); `getTransaction` API documentation (`https://docs.infura.io/reference/stellar/json-rpc-methods/gettransaction/`).
 - The Stellar docs' operation examples display candidate hash `1768d762bedf3129a00ec095d1aaed4c378dc3f55250758ed5008992b303303b` and timestamp `2024-02-22T10:50:50Z`, but do not establish that this is a real Pubnet transaction. The user's direct Horizon lookup returned HTTP 404. The shared sample operation paging token `1109896858714113` decodes to high-32-bit ledger sequence `258418`, inconsistent with the displayed 2024 timestamp; Horizon documents paging tokens as opaque, so this is only an internal-consistency warning, not a valid locator. Do not use the candidate hash or token as fixture provenance.
- **Next retrieval sequence:** obtain the transaction's ledger sequence from a working Horizon transaction lookup or an indexed transaction-history source; retrieve that ledger's complete `LedgerCloseMeta` from a historical data-lake-backed `getLedgers` endpoint or the corresponding AWS `LedgerCloseMetaBatch`; verify the XDR hash and operation arms directly; then run all three pinned adapters in `decode_ledger_operations` and compare full canonical `ops-1` output. `getTransaction` must not be assumed to have historical data-lake access.
- No XDR fixture, SDK decode, or historical `ops-1` parity is claimed by this research note.
- **Phase 9 Corrective Unit — Envelope Summary vs. `tx_processing` Limit Separation (independently reviewed and accepted on 2026-12-03; implementation commit `0c56af681c440e6d0902c96962f42555222f9637`):**
  - **Defect & Correction:** Removed the erroneous `MaxProjectedOperationTxs` (`32`) cap from transaction-set envelope counting across Go ([`internal/adapter/goingest/op_projection.go`](internal/adapter/goingest/op_projection.go)), JavaScript ([`adapters/js-xdr-adapter/src/op_projection.js`](adapters/js-xdr-adapter/src/op_projection.js)), and Rust ([`adapters/rust-xdr-adapter/src/op_projection.rs`](adapters/rust-xdr-adapter/src/op_projection.rs)), using overflow-checked `uint32` counting without intermediate envelope allocation while preserving the independent `32`-entry `tx_processing` limit, `200`-op limit, and `24 KiB` serialized projection limit. Clarified this separation in [`docs/architecture/operation-projection-ops1.md`](docs/architecture/operation-projection-ops1.md) and added `> 32` (`40`) envelope boundary tests in [`internal/adapter/goingest/op_boundary_test.go`](internal/adapter/goingest/op_boundary_test.go), [`adapters/js-xdr-adapter/test/op_projection.test.js`](adapters/js-xdr-adapter/test/op_projection.test.js), and [`adapters/rust-xdr-adapter/src/op_projection.rs`](adapters/rust-xdr-adapter/src/op_projection.rs).
  - **Historical Ledger 50489368 Findings (`/tmp/stellar-ledger-50489368.metadata.xdr`, `1,537,368` B, SHA-256 `d6b969e4c115c06e5c9255fb64765611057c72ba06d9a7434a1fa983128778a1`):** `LedgerCloseMetaV1` (`protocol_version: 20`) contains `453` envelopes in `tx_set` and `453` entries in `tx_processing`. `go-ingest` `decode_ledger_meta` succeeded (`exit=0`, `transactions.total: 453`). Under `decode_ledger_operations`, all three adapters (`go-ingest`, `js-xdr`, `rust-xdr`) passed `tx_set_summary` counting without failing on envelope count and rejected at `tx_processing` with `projection_limit_exceeded` (`453 > 32`); because no `ops-1` projection is emitted, three-way `ops-1` canonical comparison is not applicable to ledger `50489368`.
  - **Locally Reported Verification Results (not GitHub Actions CI):**
    - `cd adapters/js-xdr-adapter && npm ci && npm run check && npm test`: passed (`11/11`).
    - `cd adapters/rust-xdr-adapter && cargo fmt --check && cargo check --locked && cargo test --locked && cargo build --release --locked`: passed (`9/9`).
    - `go test ./internal/adapter/goingest/... -count=1`: passed (`10.029s`).
    - `go test ./... -count=1`: passed across all Go packages.
    - `go test -race ./... -count=1`: all packages passed except `TestWorker_CompareSecurityCannotOverrideNodeOrEnv` timed out at `20.04s` (`signal: killed`); isolated `go test -race ./cmd/workbench-worker -count=1` subsequently passed (`212.430s`).
    - `go vet ./...` and `git diff --check`: passed (`gofmt -l .` clean on all modified files; pre-existing `tools/inspect-ledger-features/main.go` untouched).
  - **CI Status:** No GitHub Actions push run or status checks were observed for this corrective commit.
- **Independent Review (2026-12-03):** Accepted after inspecting the live branch commit, all three adapter implementations, boundary tests, and the revised contract. Confirmed the 32-entry cap is applied to `tx_processing` only; complete V0/V1/V2 transaction-set envelope counting uses allocation-free traversal and checked uint32 conversion; the 200-operation-result and 24 KiB serialized projection limits remain in place. The 40-envelope/32-processing tests cover V0/V1/V2 in Go, JavaScript, and Rust. No implementation blocker was found in this corrective change.
  - **Verification qualification:** Test commands and results below are locally reported by the implementation agent, not independently rerun in this review. `go test ./... -count=1`, Go vet, formatting, diff check, JS checks/tests (11/11), and Rust fmt/check/tests (9/9)/release build were reported passing. The full `go test -race ./... -count=1` did **not** pass cleanly: `TestWorker_CompareSecurityCannotOverrideNodeOrEnv` timed out at 20.04s; the isolated worker race package subsequently passed (212.430s). Treat the full race-suite timeout as unresolved verification debt, not a pass.
  - **GitHub verification:** Remote branch head confirmed at `0c56af681c440e6d0902c96962f42555222f9637`; commit is unsigned. GitHub Actions returned zero workflow runs and commit status returned zero checks (`state: pending`). No CI pass is claimed.
  - **Historical fixture:** Ledger `50489368` confirms the corrected envelope-summary path for 453 envelopes, but also has 453 `tx_processing` entries and is correctly rejected by the 32-entry projection limit. It is not a valid `ops-1` parity fixture.
- **Unit 6 handoff (superseded by Unit 7 progress below):** Proceeded to Phase 9 Unit 7 historical XDR retrieval and three-adapter `ops-1` parity verification.

### Unit 7 Hubble retrieval lead (2026-12-03)
- **New primary discovery path:** Stellar Development Foundation's Hubble BigQuery dataset, `crypto-stellar.crypto_stellar`, exposes `history_operations`, `history_transactions`, and `history_ledgers`. Official Hubble docs state the operations table is partitioned by `batch_run_date` and clustered by `transaction_id` and `type`; transaction records expose `id`, `transaction_hash`, `ledger_sequence`, and raw base64 XDR field `tx_meta`. Public source definitions in `stellar/stellar-dbt-public` confirm the relevant source columns.
- **Targeted operation 25/26 discovery query (run in BigQuery UI using a user-owned billing project):**
  ```sql
  SELECT
    op.ledger_sequence,
    ledger.protocol_version,
    ledger.transaction_count,
    ledger.operation_count AS ledger_operation_count,
    op.id AS operation_id,
    op.type,
    op.type_string,
    op.transaction_id,
    tx.transaction_hash,
    tx.operation_count AS transaction_operation_count,
    tx.tx_envelope,
    tx.tx_meta
  FROM `crypto-stellar.crypto_stellar.history_operations` AS op
  JOIN `crypto-stellar.crypto_stellar.history_transactions` AS tx
    ON tx.id = op.transaction_id
  JOIN `crypto-stellar.crypto_stellar.history_ledgers` AS ledger
    ON ledger.sequence = op.ledger_sequence
  WHERE op.batch_run_date >= DATETIME '2024-03-19 00:00:00'
    AND op.type IN (25, 26)
    AND ledger.transaction_count BETWEEN 1 AND 32
    AND ledger.operation_count <= 200
  ORDER BY op.ledger_sequence, op.id
  LIMIT 100
  ```
- **Low-volume parity-ledger discovery query:**
  ```sql
  SELECT sequence, protocol_version, transaction_count, operation_count, closed_at
  FROM `crypto-stellar.crypto_stellar.history_ledgers`
  WHERE batch_run_date >= DATETIME '2024-03-19 00:00:00'
    AND protocol_version >= 20
    AND transaction_count BETWEEN 1 AND 32
    AND operation_count <= 200
  ORDER BY sequence DESC
  LIMIT 100
  ```
- Hubble docs caution that `LIMIT` does not reduce bytes scanned; use the partition filter and BigQuery dry-run/cost estimate before executing. SDF's public dataset is available, but external users pay their own query processing costs. No Hubble query has been executed in this workbench session and no candidate ledger/hash is yet verified.
- **Fixture workflow:** validate the transaction hash and operation type from the index row; retrieve the candidate ledger's complete `LedgerCloseMeta` from AWS Public Blockchain SEP-0054 archive or a data-lake-backed RPC `getLedgers`; verify downloaded XDR size/hash, ledger sequence, direct operation discriminant, and SDK decoding. Run `decode_ledger_operations` with all three pinned adapters and compare full canonical `ops-1` JSON only if `tx_processing <= 32`, total `op_result_codes <= 200`, and the 24 KiB projection ceiling is respected.
- **Legacy metadata caveat:** Hubble's raw `tx_meta` is per-transaction XDR, not a complete `LedgerCloseMeta`. It can help inspect historical `TransactionMeta` versions, but does not by itself produce a complete authentic ledger fixture. Existing AWS `v1.1` observations still show `TransactionMetaV4` across the nine inspected captures. Do not claim V0/V1/V3 fixture coverage until direct XDR inspection of a provenance-backed raw fixture proves it.
- **External references:** SDF Hubble query guidance (`https://developers.stellar.org/docs/data/analytics/hubble/analyst-guide/optimizing-queries`), Hubble overview (`https://stellar.org/blog/developers/try-our-new-analytics-dataset`), ingestion overview (`https://developers.stellar.org/docs/data/analytics/hubble/developer-guide/source-system-ingestion/overview`), public ETL/schema repositories (`https://github.com/stellar/stellar-etl`, `https://github.com/stellar/stellar-dbt-public`), and SEP-0054 (`https://github.com/stellar/stellar-protocol/blob/master/ecosystem/sep-0054.md`).
### Phase 9 Unit 7: Authentic Historical Parity & Gap Report (2026-12-03 — `93bf04bb67e1eaec52686e28ffa79ff61dadc08d`, `e4e0596a069adb7da909f3894db4800229227339`, `3d72b4e`, `196de7e`, `41afa61`, `b1f6a20bfe3abface11430e3b063b8eda8a207c9`; open)
- **Timeout-Revert Correction (`3d72b4e`):** Reverted unnecessary 60s timeouts in `TestWorker_RunOps1_GoIngest` and `TestWorker_CompareV1_PopulatesComparisonContext` back to `adapter.DefaultTimeoutMs` (`30000` ms) in [`cmd/workbench-worker/op_compare_test.go`](cmd/workbench-worker/op_compare_test.go), retaining `60000` ms only on `TestWorker_CompareOps1_HistoricalFixtureFromEnv` (Node ESM cold-start rationale).
- **Qualifying Historical `ops-1` Three-Adapter Parity (AWS Public Blockchain `v1.1/stellar/ledgers/pubnet`, MIT-0):**
  - **Ledger `20000000`** (Protocol `10`, `LedgerCloseMetaV0`, `25` `tx_v0` envelopes, `25` `tx_processing` entries [`22` `txSUCCESS`, `3` `txFAILED`], `54` operations [`CHANGE_TRUST`: `1`, `MANAGE_SELL_OFFER`: `41`, `PAYMENT`: `3`, `SET_OPTIONS`: `9`], `TransactionMetaV4`: `25`; `20000000.xdr.zst` `9,277` B SHA-256 `03cce9759b867a6328bdf4aca539ff4b1d7a19306e8f31a916e9471e9949fba0`; `lcm_20000000.xdr` `48,916` B SHA-256 `1746cd104cc2bf58a0cff80d28adf7a67ba967314b59c8d27e0f0554e7d6baeb`): `go-ingest` (`v0.9.0`), `js-xdr` (`17.4.0`), and `rust-xdr` (`30.0.0`) produced byte-for-byte identical canonical `ops-1` JSON (`7,948` B, SHA-256 `de79298c7cd1a92be418ef9ca26ae5deb1123abc88dcaf5e322dd52f4d08fb46`); `TestWorker_CompareOps1_HistoricalFixtureFromEnv` passed (`221` field comparisons, `0` discrepancies, `projection_sha256: 01cac381f47be55a63148674266d1dc934706fb7e44c173c35090ff344e026b0`).
  - **Ledger `25000000`** (Protocol `11`, `LedgerCloseMetaV0`, `14` `tx_v0` envelopes, `14` `tx_processing` entries [`12` `txSUCCESS`, `2` `txFAILED`], `26` operations [`MANAGE_SELL_OFFER`: `21`, `PAYMENT`: `4`, `SET_OPTIONS`: `1`], `TransactionMetaV4`: `14`; `25000000.xdr.zst` `7,146` B SHA-256 `ff381cda507779ad92f866c271b754b484709ca12a72ee73043150cee8127f23`; `lcm_25000000.xdr` `38,008` B SHA-256 `9ae0aecdde4f6cd5459284e7b2aca5aff5b9193a7c747693227345ebda7e1a35`): `go-ingest` (`v0.9.0`), `js-xdr` (`17.4.0`), and `rust-xdr` (`30.0.0`) produced byte-for-byte identical canonical `ops-1` JSON (`4,519` B, SHA-256 `7d2a494f956960c8127f08466d42c526062030a833fceae59676b5111adfe387`); `TestWorker_CompareOps1_HistoricalFixtureFromEnv` passed (`126` field comparisons, `0` discrepancies, `projection_sha256: 154eff0d639b620dc0fb2f3da5a5242921d213b2d0ce0d639bbec730a1e9e693`).
  - Added opt-in regression test `TestWorker_CompareOps1_HistoricalFixtureFromEnv` in [`cmd/workbench-worker/op_compare_test.go`](cmd/workbench-worker/op_compare_test.go) (with explicit non-nil `ProjectionSHA256` and `BundleManifestSHA256` assertions across all 3 runs) and recorded fixture provenance in [`docs/validation/historical-fixture-inventory.md`](docs/validation/historical-fixture-inventory.md).
- **Qualifying Historical `ops-1` Three-Adapter Parity (Testnet `Test SDF Network ; September 2015`, not Pubnet — independently reproduced `2026-12-03`):**
  - **Ledger `5818357`** (AWS Public Blockchain `v1.1/stellar/ledgers/testnet/2025-12-18/FFA81BFF--5760000-5823999/FFA7380A--5818357.xdr.zst`; Protocol `30`, `LedgerCloseMetaV2`, `20` txs / `20` `tx_processing`, `20` ops incl. **Op `25` (`EXTEND_FOOTPRINT_TTL`)** at `tx_index=7` `5f20f76980a2ba2b99045ef946a118f64cc3e84f58d19a1bfec65b4109e0cd59` and `tx_index=16` `63d700d45dfc81e80dce2b666e5bf0f24f9b114e483f29f7fdabc7c141318972`, `TransactionMetaV4`: `20`; `.xdr.zst` `25,241` B SHA-256 `26108d1316028d42b42963f61bcfcb22f7ba8f35264e738b2ef6c332f037439f`; `lcm_5818357.xdr` `350,076` B SHA-256 `beb49ed5c832db9afbf58daef37f50f7d1691a99bb9cc6cfc966913a99ddfa09`; header hash `b9fdbef4ddcb50ebd91566885027613f17c1f5ceb5af739b73fabdf28634662d`): `WORKBENCH_HISTORICAL_LCM_PATH=.../lcm_5818357.xdr go test ./cmd/workbench-worker -v -run TestWorker_CompareOps1_HistoricalFixtureFromEnv -count=1` exited `0` (`158` field comparisons, `0` discrepancies, `projection_sha256: 857267a2c416313b777adbf6d76b948c437c016d6a551ad2d513fae25b3d72fb`).
  - **Ledger `6059628`** (`https://soroban-testnet.stellar.org` `getLedgers` `startLedger=6059628`; Protocol `30`, `LedgerCloseMetaV2`, `23` txs / `23` `tx_processing`, `22` op results incl. **Op `26` (`RESTORE_FOOTPRINT`)** at `tx_index=17` `76813c13c087ac3f8a95278da16301fc3bf2d9d429251064dae0fb5b6cf22720`, `TransactionMetaV4`: `23`; `lcm_6059628.xdr` `203,264` B SHA-256 `6f240a6d9bdb35e1d06f7da46a7843bc9b0763bc939ff7a74ca7f2c100841c9f`; header hash `421f0bc85b6ae2c1a26dc6d28063641b98e098ba1d50b94209afc3e8e5090f3f`): `WORKBENCH_HISTORICAL_LCM_PATH=.../lcm_6059628.xdr go test ./cmd/workbench-worker -v -run TestWorker_CompareOps1_HistoricalFixtureFromEnv -count=1` exited `0` (`180` field comparisons, `0` discrepancies, `projection_sha256: 661badec5df4aa405655530d90430de2fbdd2b2ca49fd3a6db9048eb214f753f`).
- **Additional Historical Source Investigation & Retrieval Blockers:**
  - **Hubble BigQuery (`crypto-stellar.crypto_stellar`):** `bq` and `gcloud` CLI tools are not installed in this environment (`which bq gcloud` returned no binaries); Queries A and B could not be executed.
  - **Horizon & Stellar RPC Retention:** `https://horizon.stellar.org` starts at `59497201` (scanned `59497201`+ and `65695001`+ windows had `0` ledgers with `1..32` txs; recent 2,000 operations had `0` type `25` or `26` records); `https://mainnet.sorobanrpc.com` `getLedgers` covers only `65684137`–`65805097` (~7 days, returning `-32600` for `29000000` and `50500000`).
  - **Stellar Core History Archive (`https://history.stellar.org/prd/core-live/core_live_001/.well-known/stellar-history.json`):** Exposes checkpoint buckets, headers, transactions, and results (`currentLedger: 65806719`), not `LedgerCloseMeta`.
  - **AWS Protocol 20 Activation Probe (`50310000..50310029`):** All 30 `.xdr.zst` objects were `>= 35 KB` (no low-volume `<= 32`-tx P20+ candidate found without Hubble index).
  - **AWS `v1.0/stellar/` & Testnet `v1.1` Archive Probe (`2026-12-03`):** `v1.0/stellar/` returned `0` keys; `v1.1/stellar/ledgers/testnet/2025-06-18/` (`703999`: Proto `23`, `0` txs) and `2025-08-14/` (`2156494`: Proto `24`, `TransactionMetaV4`) did not yield pre-`V4` `TransactionMeta`.
  - **Unresolved Gaps & Scope Decision Package:** See [`docs/validation/unit7-scope-decision.md`](docs/validation/unit7-scope-decision.md) (current `feat/phase9-operation-conformance` document, updated with reproduced Testnet evidence in `b1f6a20bfe3abface11430e3b063b8eda8a207c9`) for the requirement-by-requirement evidence matrix and project-owner decision options. Operation `25`, Operation `26`, and Protocol 20+ `LedgerCloseMetaV2` are now verified on authentic **Testnet** captures (`5818357`, `6059628`); authentic **`TransactionMeta` `V0`, `V1`, `V3`** full-ledger captures (and Pubnet-only Ops `25`/`26` + `LedgerCloseMetaV1` if required) remain open.
- **Locally Reported Verification Results (not GitHub Actions CI):**
  - `go test -v ./cmd/workbench-worker -run "TestWorker_RunOps1_GoIngest|TestWorker_CompareV1_PopulatesComparisonContext" -count=1`: passed (`1.05s`, `13.01s`).
  - `go test ./... -count=1`: passed across all 13 Go test packages after `3d72b4e`.
  - `go vet ./...` and `git diff --check`: passed after `3d72b4e`.
  - `cd adapters/js-xdr-adapter && npm run check && npm test`: passed (`11/11`).
  - `cd adapters/rust-xdr-adapter && cargo fmt --check && cargo check --locked && cargo test --locked`: passed (`9/9`).
  - Historical `go test -race -p 1 ./... -count=1` on `e4e0596` timed out in `cmd/workbench-worker` (`V1_empty_tx_set`, `V1_truncated_257_txs`, `TestWorker_CompareSecurityCannotOverrideNodeOrEnv` at `20.14s`), while isolated `go test -race ./cmd/workbench-worker -count=1` passed (`226.842s`).
- **Historical CI Status (superseded by green `Core Engine CI` run `48647635048` / run #27 below):** Prior to PR #4 CI verification, no push workflow run had been observed on `feat/phase9-operation-conformance`.
- **Historical Next Task (superseded by Unit 7 completion below):** Previously blocked on authentic `TransactionMetaV3` retrieval and `V0`/`V1` owner scope decision.


### Phase 9 Unit 7 Retrieval Research Update (2026-12-03)
- Inspected the repository-pinned `github.com/stellar/go-stellar-sdk v0.9.0` Captive Core TOML implementation.
- Identified a critical configuration hazard: `CaptiveCoreTomlParams.EmitVerboseMeta=true` can enable `BACKFILL_STELLAR_ASSET_EVENTS`, which makes historical protocol <=22 transactions emit `TransactionMetaV4`. Do not use verbose metadata for Unit 7 historical-variant capture.
- Required explicit settings: `EmitVerboseMeta=false`, `EmitUnifiedEvents=false`, `EmitUnifiedEventsBeforeProtocol22=false`, and `BackfillRestoreMeta=&false`; inspect generated TOML and require `EMIT_CLASSIC_EVENTS=false`, `BACKFILL_STELLAR_ASSET_EVENTS=false`, `BACKFILL_RESTORE_META=false`.
- Captive Core bounded-range retrieval returns full `LedgerCloseMeta` and requires a trusted history archive. CAP-0001 and protocol-era evidence guide V0/V1/V3 candidate ranges; direct XDR inspection remains mandatory.
- Research documented in `docs/validation/unit7-scope-decision.md`. This was source inspection only: no Core binary was available, no replay was run, no fixture or parity result is claimed.
- **Captive Core Execution Blocker Check (2026-12-03, post-`f133785`):** Confirmed Captive Core replay cannot execute in this environment: `which stellar-core` returned not found, `find /usr /opt /home -maxdepth 3 -name "*stellar-core*"` found no binary, `apt-cache policy stellar-core` returned `Unable to locate package stellar-core`, and `docker images` contains no `stellar-core` image. Direct inspection of `go-stellar-sdk@v0.9.0/ingest/ledgerbackend/toml.go` (lines 540–645) also confirms that when `EmitVerboseMeta=false`, `EmitUnifiedEvents=false`, and `EmitUnifiedEventsBeforeProtocol22=false`, `EMIT_CLASSIC_EVENTS` and `BACKFILL_STELLAR_ASSET_EVENTS` are omitted unless explicitly set on `CaptiveCoreToml` (`EnableEmitClassicEvents`, `EnableBackfillStellarAssetEvents`) or in a base TOML. No replay was executed and no V0/V1/V3 fixtures were retrieved.
- **Historical next task (superseded by Unit 7 completion below):** Superseded by the owner's `2026-12-09` `V0`/`V1` waiver and completed Pubnet `50496895` `V3` verification.


### Phase 9 Unit 7 Historical Ledger-Header Chain Calibration (2026-12-08)

**Purpose and scope:** Two adjacent bounded Stellar Core `verify-checkpoints` runs were completed to measure historical ledger-header chain verification. This is separate from authentic historical `LedgerCloseMeta` retrieval and does not close Unit 7.

**Execution environment (operator-reported):**
- Binary: `/usr/bin/stellar-core`, version `30.0.0`.
- Stellar Core source commit: `0e49751aa9ddf892302cca02cea7f3f5d97df9f1`.
- Repository branch: `feat/phase9-operation-conformance`.
- Repository HEAD before and after both runs: `04ea08fb5611e0abb83f2bdb2aad1ccd0a6459d1`.
- Working tree reported clean before and after.
- Both runs used isolated temporary databases/configurations and output directories. No repository, persistent Core configuration, commits, pushes, or issues were changed during the benchmark.

**Segment results:**

| Measure | Segment 1 | Segment 2 |
|---|---:|---:|
| Isolated directory | `/tmp/unit7_bench_65536` | `/tmp/unit7_bench_65536_second` |
| Trust anchor | Ledger `65890239`, hash `16272b859f204e84de7df493caa6eab354fbf86a23af5ac37c18e2104e459f91` (live SCP anchor) | Ledger `65824767`, hash `0fc06df7e4cda14b8d72691086016335533afbd5d323e60285b66ccbc542a692` (Segment 1 verified output) |
| Verified header range | `65824704..65890239` | `65759232..65824767` |
| Header verifications | `65,536` | `65,536` |
| Checkpoint files | `1,024` | `1,024` |
| Verification batches | `16` | `16` |
| Wall time | `69.98s` | `65.51s` |
| CPU user / system | `134.65s / 34.07s` | `125.76s / 31.17s` |
| Peak RSS | `37,436 KB` (`~36.56 MiB`) | `36,520 KB` (`~35.66 MiB`) |
| Swap | `0` | `0` |
| Disk used | `8.6 MB` | `9.2 MB` |
| Core warnings / errors | `0 / 0` | `0 / 0` |
| Exit code | `0` | `0` |
| Output JSON checkpoint entries | `1,024` | `1,024` |
| Output JSON SHA-256 | `984c1ed15b35ee50c3f39425140e705098a9e7856af0265652ae33cdf30a11c0` | `1ba4860bbf0e5fd44e699f61bd15c80981e45cff5efdfd858fc5e0c95a6bc9bc` |

Segment 1 output's lowest checkpoint entry was ledger `65824767` with hash `0fc06df7e4cda14b8d72691086016335533afbd5d323e60285b66ccbc542a692`. Segment 2 used that exact ledger/hash as its incoming trust anchor and produced a lowest checkpoint entry at ledger `65759295` with hash `673a523cdf19fb505eb50a227d3c4a4dfc65de5a489b7fdd1b8122ce75c7758f`.

**Combined coverage accounting:** The two inclusive ranges overlap on the 64-header checkpoint `65824704..65824767`. Therefore, the runs performed `131,072` header verifications in total, covering `131,008` unique consecutive ledger headers across the union `65759232..65890239`. Do not describe this as 131,072 unique headers.

**Verification basis reported by the operator:** Stellar Core logs recorded 1,024 checkpoint downloads and 1,024 per-ledger trusted-hash checks per segment, with 16 completed verification batches. Source inspection of `VerifyLedgerChainWork::verifyHistoryOfSingleCheckpoint` in the reported Core source commit identified per-entry header SHA-256 validation, previous-hash linkage, contiguous ledger sequence checks, and trusted checkpoint endpoint validation. These are ledger-header chain checks, not `LedgerCloseMeta` authenticity checks.

**Output integrity references:**
- Segment 1: `/tmp/unit7_bench_65536/verified.json`, SHA-256 `984c1ed15b35ee50c3f39425140e705098a9e7856af0265652ae33cdf30a11c0`.
- Segment 2: `/tmp/unit7_bench_65536_second/verified.json`, SHA-256 `1ba4860bbf0e5fd44e699f61bd15c80981e45cff5efdfd858fc5e0c95a6bc9bc`.
- Earlier single-checkpoint output retained at `/tmp/unit7_bench_vcheckpoints/verified.json` and `/tmp/unit7_bench_64hdrs/verified.json`, each SHA-256 `d091e5597cfe0f9e660e1593ec9ab5e069a289fd7124d37cfa889bc17de6070e`.

**Operational note:** A separate agent/API request returned HTTP 503 due to unavailable Gemini capacity. This was not a Stellar Core verification error; both local Core commands are reported to have exited successfully. The command outputs remain on the operator's machine and were not uploaded to the repository.

**Interpretation and limitations:**
- The two runs demonstrate repeatable bounded verification of adjacent ledger-header ranges on the reported Core build, with approximately 65–70 seconds wall time and under 37 MiB peak RSS per 65,536-header run.
- This does not establish authenticity or availability of complete historical `LedgerCloseMeta` captures.
- It does not demonstrate authentic nested `TransactionMetaV0`, `V1`, or `V3` coverage, nor three-adapter `ops-1` parity for those variants.
- It does not replace the outstanding historical fixture and provenance requirements in this Unit 7 decision package.

**Historical status / next task (superseded by Unit 7 completion below):** Superseded by the `2026-12-09` owner decision and `2026-12-10` Pubnet `50496895` `V3` verification.


### Phase 9 Unit 7 Captive Core Variant-Selection Finding (2026-12-08)

**Purpose:** Record the operator-reported bounded Captive Core retrieval attempt and the resulting Stellar Core source-level limitation. This update does not close Unit 7 or approve Option A.

**Execution identity and repository state (operator-reported):**
- Stellar Core: `30.0.0`, source commit `0e49751aa9ddf892302cca02cea7f3f5d97df9f1`.
- Go: `go1.25.1 linux/amd64`; repository SDK: `github.com/stellar/go-stellar-sdk v0.9.0`.
- Local repository HEAD before/after: `04ea08fb5611e0abb83f2bdb2aad1ccd0a6459d1`; remote feature branch HEAD: `906607897ef5c1d91447c6c3d609ec02aec4cb4d`.
- Working tree reported clean. No repository files, commits, branches, PRs, issues, or persistent Core configuration were changed. Captures/logs remain under `/tmp/unit7_captive_core/`.

**Safe Captive Core configuration:** The operator generated TOML through the pinned SDK with `EmitVerboseMeta=false`, `EmitUnifiedEvents=false`, `EmitUnifiedEventsBeforeProtocol22=false`, `BackfillRestoreMeta=false`, `EnableEmitClassicEvents=false`, `EnableBackfillStellarAssetEvents=false`, and `Strict=true`. The inspected TOML explicitly contained `EMIT_CLASSIC_EVENTS=false`, `BACKFILL_STELLAR_ASSET_EVENTS=false`, and `BACKFILL_RESTORE_META=false`, using an isolated storage path and the SDF Pubnet history archive.

**Attempted complete LCM capture — ledger `19000063`:**
- Network: Pubnet; protocol: `9`; outer `LedgerCloseMetaV0` / `TransactionSetV0`.
- Retrieval: `BoundedRange(19000063, 19000063)`; reported duration `8m11.195s`.
- Raw XDR: `13,468` bytes; SHA-256 `99b07b06b71a4bbc398d21c1930551ce64674f3f044d0187f67a84390876975f`.
- Inspector result: `9` transactions, `9` `tx_processing` entries, `18` operations, all within Unit 7 limits; nested metadata was `TransactionMetaV2: 9`, **not V0**.
- The existing `TestWorker_CompareOps1_HistoricalFixtureFromEnv` reportedly passed across all three adapters: `runs=3`, `field_comparisons=88`, `discrepancies=0`, projection SHA-256 `096dec4f3d81e557baa984548b096cf54388827d92abdf669624aea7da26c0c3`. This is V2 parity evidence only and does not satisfy the V0 requirement.
- The operator reports that the LCM header hash `bfe10a1f1ae6c8a6b59df3f8e68111766380ded482d574d6f4adfa00d197cad0` was corroborated against the corresponding history-archive ledger header. The Captive Core SDK path used for this attempt did not pass `--trusted-checkpoint-hashes`; record this as a provenance/trust limitation rather than treating the header cross-check as a complete independent trust-chain verification.

**Core 30 source-level finding (operator-reported direct source inspection):**
- In Stellar Core `TransactionMeta.cpp`, `TransactionMetaBuilder::TransactionMetaWrapper` states that Core no longer supports producing/consuming TransactionMeta variants `0` and `1`, and its version switch handles only `2`, `3`, and `4`.
- Therefore, this Core 30 build cannot be used to retrieve authentic TransactionMetaV0 or V1 through Captive Core, regardless of the tested TOML configuration. The V0 attempt returning V2 is consistent with that source.
- A qualifying V0/V1 capture now requires either an existing provenance-backed archive retaining complete pre-normalized LCM XDR, or an appropriate historical Stellar Core release capable of emitting the relevant variant. Compatibility of older Core releases with the current history archive has not been established.
- Core 30 can emit TransactionMetaV3 for Protocol 20–22 when backfill is disabled. The sampled Pubnet checkpoint windows (`50310015..50312063`, reported minimum transaction count 56, and ledger `56200063`, 119 transactions) did not yield a qualifying ledger with `<=32` transactions. This is a limited sample, not proof that no qualifying ledger exists.

**Execution and test notes:**
- The Gemini model/API request returned HTTP 503 for lack of capacity. This was an external analysis-service failure, not a Stellar Core or parity-test failure.
- Stage 2 replay for ledgers `20000000` / `25000000` was correctly not repeated after the Core source inspection established that Core 30 emits V2 for pre-Protocol-20 history with the selected backfill settings.
- No V0/V1/V3 qualifying capture was obtained by this attempt.

**Historical status / next task (superseded by Unit 7 completion below):** Superseded by the `2026-12-09` owner decision and `2026-12-10` Pubnet `50496895` `V3` verification.


### Phase 9 Unit 7 Historical LCM Feasibility Boundary (2026-12-08)

**New operator-reported historical Core release investigation:** The read-only tag/source survey reports that the METADATA_OUTPUT_STREAM configuration and complete LedgerCloseMeta output were introduced in Stellar Core v12.3.0, while Core had already switched transaction metadata construction to TransactionMetaV2 in v12.2.0. Earlier releases (v9.x through v12.1.x) emitted V0/V1 transaction metadata to per-transaction history storage, but did not produce complete LedgerCloseMeta records. On this evidence, no released Stellar Core version emitted a network-derived complete LCM containing nested TransactionMetaV0 or TransactionMetaV1.

**Consequence:** The prior V0/V1 complete-LCM retrieval objective is structurally impossible through released Stellar Core history replay. A pre-normalized complete-LCM archive cannot provide those variants if no such LCM was emitted in the first place. Hubble's per-transaction tx_meta may support a different per-transaction metadata test, but it is not a complete LCM and cannot silently substitute for the existing requirement.

**Remaining retrievable LCM variant:** TransactionMetaV3 remains a legitimate complete-LCM target for Pubnet Protocols 20–22 using Core 30.0.0 with backfill disabled. The operator proposes a zero-cost candidate filter using bounded HTTP HEAD requests and selective downloads/parsing of SDF history archive transactions-*.xdr.gz checkpoint files to find ledgers with 1–32 transactions and no more than 200 operations. This candidate-discovery procedure has not yet been executed or validated; it must first establish how archive transaction files map to individual ledger sequences and whether their contents provide reliable transaction/operation counts.

**Trust and cost boundary:** Header hash corroboration alone does not authenticate the tx_processing metadata payload. Any final Core-replayed LCM fixture must be derived from an authenticated checkpoint using the trusted-checkpoint-hash path, with raw XDR and logs retained. The previously calibrated adjacent header-chain runs cover 131,008 unique headers; extrapolated full-chain verification time in the supplied investigation is an estimate, not a completed run. No BigQuery query is authorized without a dry-run cost estimate and explicit approval.

**Owner scope decision required:** The owner must decide whether the V0/V1 requirement is (a) waived as complete-LCM variants that Stellar Core never emitted, or (b) explicitly redefined as per-transaction V0/V1 metadata verification using authentic transaction-level XDR, which is a scope change and does not establish full-LCM parity. TransactionMetaV3 complete-LCM retrieval remains a separate outstanding task. No choice is implied by this evidence update.

**Execution status:** The supplied investigation was read-only. It reports no legacy Core builds, no V3 candidate downloads/replay, no BigQuery query, and no repository edits by the local operator. The repository owner has not approved a scope change or waiver.

**Historical next task (superseded by Unit 7 completion below):** Superseded by the `2026-12-09` owner decision and `2026-12-10` Pubnet `50496895` `V3` verification.

---

### Phase 9 Unit 7 Owner Decision & Authorized `TransactionMetaV3` Verification (2026-12-09)

- **Owner Scope Decisions (Explicitly Approved):**
  1. **Waive authentic complete-`LedgerCloseMeta` `TransactionMetaV0` and `TransactionMetaV1` coverage:** Based on the historical Stellar Core source investigation (`v9.x`–`v12.1.x` predated `METADATA_OUTPUT_STREAM` / `LedgerCloseMeta`; `v12.2.0` switched to `V2` before `v12.3.0` introduced `LedgerCloseMeta`), do not continue searching for complete-`LCM` `V0`/`V1` records via historical Core replay. Synthetic `V0`/`V1` coverage remains in place.
  2. **Defer per-transaction metadata testing:** Do not redefine Unit 7 `V0`/`V1` coverage as per-transaction metadata testing; defer any per-transaction `tx_meta` track to a possible future phase.
  3. **Proceed with authentic `TransactionMetaV3` complete-`LCM` verification:** Target candidate **Pubnet ledger `50496895`** (Protocol `20`, `26` transactions, `83` operations, checkpoint boundary `50496895 % 64 == 63`; `transactions-0302857f.xdr.gz` `1,602,201` B SHA-256 `d3e5f52713a4f8efc14264db74b8c804003da00d213c84b91bd3ca77ab57d99f`; `ledger-0302857f.xdr.gz` `15,020` B SHA-256 `18397ab48a05f95cbc942d2d8969a693dca4442c3188723f422824465bbb7ddf`).
  4. **Authorize bounded trusted-checkpoint verification for `50496895`:** Authenticate the hash chain downward from verified checkpoint `65759295` to `50496895` (`15,262,400` ledgers / `238,475` checkpoints; estimated `4.2–4.5` hours) in resumable `~1–2M`-ledger segments, validating segment overlap and continuity, and **stop for review before Core replay**.
  5. **Unit 7 Status:** Unit 7 remains **OPEN** until `50496895` checkpoint authentication, conditional Core `30.0.0` non-backfill replay, nested `TransactionMetaV3` + `ops-1` limit verification (`tx_processing <= 32`, `ops <= 200`, `<= 24,576` B), and three-adapter parity all pass. Unit 8 must not begin prematurely.
- **Historical next task (completed below):** Executed the authorized bounded trusted-checkpoint verification, Step 5 Core `30.0.0` replay, Core `85` vs. `83` reconciliation, and Step 6 three-adapter parity.

---

### Phase 9 Unit 7 Formal Closure & Green CI Verification (2026-12-10 — `9104f9617fec6e42ade73057f02fc9e291906c10`, `e16e70fae162d3a5654a5d9969a9a87242fcfb80`)

- **Unit 7 Status:** **FORMALLY COMPLETE.** All Unit 7 technical verification, documentation reconciliation (`9104f9617fec6e42ade73057f02fc9e291906c10`), Go formatting CI fix (`e16e70fae162d3a5654a5d9969a9a87242fcfb80`), and GitHub Actions CI verification (`Core Engine CI` run `48647635048`, run #27) have passed. Complete evidence is recorded in [`docs/validation/unit7-scope-decision.md`](docs/validation/unit7-scope-decision.md) (Section 11) and [`docs/validation/historical-fixture-inventory.md`](docs/validation/historical-fixture-inventory.md) (Section 7).
- **Preserved Owner Decisions (`0c55b78`):** Authentic complete-`LedgerCloseMeta` `TransactionMetaV0` and `TransactionMetaV1` coverage remains waived (structurally unemitted by released Stellar Core versions; synthetic `V0`/`V1` tests remain in place), and per-transaction `V0`/`V1` metadata testing remains deferred to a possible future phase.
- **SCP-Anchored Trusted-Checkpoint Verification (`65890239 → 50496895`, operator-reported & read-only audited):**
  - `13` continuous `verify-checkpoints` segments chained downward from live SCP anchor `65890239` (`16272b859f204e84de7df493caa6eab354fbf86a23af5ac37c18e2104e459f91`) to target checkpoint **`50496895`** (`3bd69b0d3584f89f1fbc2b676ef7f771ac3e07f610f2206af23ea26bcca44682`), covering `240,522` unique checkpoints (`15,393,408` ledger headers) with `0` verification errors.
  - Recorded deviations: `MAX_CONCURRENT_SUBPROCESSES=64` on `seg_04`–`seg_10` (not repeated in Step 5), `seg_10/DONE` + `summary.json` wrapper omissions, and overnight host reboot (`2026-12-09` → `2026-12-10`) clearing `/tmp` artifacts (not fabricated or silently recreated).
- **Step 5: Bounded Non-Backfill Replay & Direct XDR Inspection (`lcm_50496895.xdr`, external to repository):**
  - Stellar Core `30.0.0` (`0e49751aa9ddf892302cca02cea7f3f5d97df9f1`), `catchup 50496895/1 --trusted-hash 3bd69b0d3584f89f1fbc2b676ef7f771ac3e07f610f2206af23ea26bcca44682`, `EMIT_CLASSIC_EVENTS=false`, `BACKFILL_STELLAR_ASSET_EVENTS=false`, `BACKFILL_RESTORE_META=false`, default concurrency, `DATABASE="sqlite3://:memory:"`, exit `0` (`55:14.63`, peak RSS `2,359,732 KiB`, `0` swaps, `0` Core errors; prior timed-out attempts 1 & 2 preserved in persistent scratch directory).
  - Raw `lcm_50496895.xdr` (stored externally, not committed to Git): `113,488` B, SHA-256 `cfa5e4011fcfc62b17be8e49053d2ea9aed68f258d1866a8daf2e12cf9a6957f`; Pubnet Protocol `20`; outer `LedgerCloseMetaV1`; **`26` nested `TransactionMetaV3` (`100%`)**; `26` `tx_processing` (`<= 32`); `83` actual operations and `83` `op_result_codes` (`<= 200`); canonical `ops-1` projection `9,479` B (`<= 24,576`); header hash `3bd69b0d3584f89f1fbc2b676ef7f771ac3e07f610f2206af23ea26bcca44682`.
  - **Core `85` vs. XDR `83` reconciliation:** `81` regular ops + `2` fee-bump inner ops = `83` actual XDR ops/results; Core `FeeBumpTransactionFrame::getNumOperations()` (`src/transactions/FeeBumpTransactionFrame.cpp:643-646`) adds `+1` per fee-bump wrapper per CAP-0015 (`83 + 2 = 85` in `ApplicableTxSetFrame::summary()`, `src/herder/TxSetFrame.cpp:2365, 2379`). No mismatch.
- **Step 6: Three-Adapter Historical Parity (locally executed, not GitHub Actions CI):**
  - `WORKBENCH_HISTORICAL_LCM_PATH=.../lcm_50496895.xdr go test -v ./cmd/workbench-worker -run '^TestWorker_CompareOps1_HistoricalFixtureFromEnv$' -count=1`: **PASS** (exit `0`, test `7.79s`, package `12.402s`, `comparison_id=cmp_1cd7f258ef8ef657430e725f43be9d89`, `runs=3`, `field_comparisons=259`, `discrepancies=0`, `projection_sha256=5b8c4a22712361c3f94897da5e030d72321a60f88791c8183a2de6df26a2a665`).
  - Verified per-adapter breakdown (`workbench-worker compare --operation decode_ledger_operations`, `cmp_1b1706d01dd69b9bea142746a29e41ac`, exit `0`): `go-ingest` (`dev` / `v0.9.0`, bundle `9953fce2395109c42dea07993d1261f7664700276e2d3cdb735fdc560f355615`), `js-xdr` (`0.1.0` / `17.4.0`, bundle `e57dc4cfcf421a290fe71f4e127eab53c74ac617bc69b03c6f97723c8cb1240f`), and `rust-xdr` (`0.1.0` / `30.0.0`, bundle `116c850dff37a56ce9a4354b9295327bc7145004529f00703ee70861e580ba55`), all `completed`/`pass`/`success` with identical canonical `projection_sha256` `5b8c4a22712361c3f94897da5e030d72321a60f88791c8183a2de6df26a2a665` (Step 5's earlier `a8679fa9...` digest was Python sorted-key JSON serialization).
- **CI Formatting Fix & GitHub Actions Verification (`e16e70fae162d3a5654a5d9969a9a87242fcfb80`):**
  - Exact one-file change: [`tools/inspect-ledger-features/main.go`](tools/inspect-ledger-features/main.go) (`gofmt` alignment on `FeatureReport` struct).
  - Local checks: `gofmt -l .` (clean), `git diff --check` (clean), `go vet ./tools/inspect-ledger-features/...` (pass), `go test -v ./tools/inspect-ledger-features/... -count=1` (`2/2` passed).
  - **GitHub Actions `Core Engine CI`:** Run ID **`48647635048`** (run **#27**, `pull_request` event, `https://github.com/LedgerWorkbench/stellar-integrity-workbench/actions/runs/48647635048`), job `Go Core Verification` (`149514020388`), **`completed` / `success`** (`2m20s`). All **13 verification steps** passed (`0` skipped, `0` failed): JS adapter install/verify, Rust adapter verify/build, Go module verification, Go formatting, `go vet`, build all packages, unit/integration tests, and race-detector tests.
- **Historical PR status at Unit 7 closure (superseded — both PR #2 and PR #4 are now merged into `main`; see Unit 8 / Post-Merge section below):** PR #2 and PR #4 were open at the time of Unit 7 closure.
- **Historical next task (completed in Unit 8 below):** Completed Phase 9 Unit 8 CI review, clean-clone verification, documentation reconciliation, and ADR-003 Section 17.2 acceptance review.

---

### Phase 9 Unit 8: CI, Documentation, Clean-Clone Verification & Acceptance Review (2026-12-10)

- **Unit 8 & Phase 9 Integration Status:** **COMPLETE — Phase 9 Units 0–8 integrated into `main`** via [PR #4](https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/4) (merge commit `ccbd60eb91f2f70017a5044b2f464e08455bef43`, merged `2026-12-10T23:15:07Z`).
- **Phase 9 Unit Summary (Units 0–8):**
  - **Unit 0 (`b98cd71`):** ADR-003 acceptance branch & `feat/phase9-operation-conformance` initialized from `main` (`39cb8a36`).
  - **Unit 1 (`cc7bb1d`):** `tools/inspect-ledger-features` and `docs/validation/historical-fixture-inventory.md`.
  - **Unit 2:** `OperationSemanticProjection` (`ops-1`), canonical enum tables, strict JSON schema, and calibrated `32` txs / `200` ops / `24 KiB` budget (`internal/evidence/op_budget_test.go`).
  - **Unit 3 (`dd44ed3`, `68c65a9`):** Go (`go-ingest`) `decode_ledger_operations` + boundary tests.
  - **Unit 4 (`3775615`, `0752089`):** JavaScript (`js-xdr`) `decode_ledger_operations` + Go/JS conformance tests.
  - **Unit 5 (`632a805`):** Rust (`rust-xdr`) `decode_ledger_operations` + Go/Rust conformance tests.
  - **Unit 6 (`21dae59`, `e7fe358`, `66d3ab2`, `5d174a2`):** Multi-way `CompareOperationProjectionsMulti`, worker `--operation` integration, `comparison_context` enforcement, and `tx_set_summary.envelope_count` corrective fix across Go/JS/Rust.
  - **Unit 7 (`93bf04b`..`2c00851`):** Authentic historical 3-adapter `ops-1` parity on Pubnet `20000000`, `25000000`, and SCP-anchored `50496895` (`TransactionMetaV3`, `259` field comparisons, `0` diffs), Testnet `5818357` (Op `25`) & `6059628` (Op `26`), owner-approved `V0`/`V1` complete-LCM waiver, Go formatting CI fix (`e16e70f`), and green `Core Engine CI` runs `48647635048` (#27) & `48658290355` (#28).
  - **Unit 8 (`7151d62` + this documentation commit):** Added `feat/phase9-operation-conformance` to `on.push.branches` in `.github/workflows/core-ci.yml`, executed full clean-clone verification, reconciled Phase 9 documentation (`README.md`, `docs/architecture/adapter-compatibility.md`, `docs/architecture/cross-sdk-comparison.md`, `docs/architecture/operation-projection-ops1.md`, `PROJECT-STATUS.md`), and audited ADR-003 Section 17.2 acceptance criteria.
- **Clean-Clone Verification (2026-12-10, fresh clone of `origin/feat/phase9-operation-conformance` at `2c00851d0b08b87b7749cb5213f2a110c80cb9af` in `/tmp/unit8_clean_clone`):**
  - Toolchains: `go1.25.1 linux/amd64`, Node `v24.21.0` / `npm 11.19.0`, `rustc 1.97.1` / `cargo 1.97.1`.
  - `(cd adapters/js-xdr-adapter && npm ci && npm run check && npm test)`: **PASS** (`11/11`, `0` failed, `0` skipped, `9.77s`, exit `0`).
  - `(cd adapters/rust-xdr-adapter && cargo fmt --check && cargo check --locked && cargo test --locked && cargo build --release --locked)`: **PASS** (`9/9`, `0` failed, release build succeeded, exit `0`).
  - `go mod verify`, `gofmt -l .` (`0` unformatted), `go vet ./...`, `go build ./...`, and binary builds (`./bin/go-ingest-adapter`, `./bin/workbench-worker`, `./bin/rust-xdr-adapter`): **PASS** (exit `0`).
  - `go test ./... -count=1`: **PASS** (`13/13` Go test packages, `cmd/workbench-worker` `102.079s`, exit `0`).
  - `go test -race ./... -count=1`: **PASS** (`13/13` Go test packages, `cmd/workbench-worker` `161.686s`, exit `0`).
  - **External fixture distinction:** Raw historical `.xdr` binaries are intentionally external to Git; `TestWorker_CompareOps1_HistoricalFixtureFromEnv` skips cleanly when `WORKBENCH_HISTORICAL_LCM_PATH` is unset, while all self-contained unit, conformance, and synthetic 3-way end-to-end tests pass without network access or local caches.
- **GitHub Actions CI Evidence:**
  - `Core Engine CI` run `48647635048` (#27, `pull_request`, `e16e70f`): `completed` / `success` (`2m20s`, all 13 verification steps passed).
  - `Core Engine CI` run `48658290355` (#28, `pull_request`, `2c00851`): `completed` / `success` (`2m18s`, all 13 verification steps passed).
  - `Core Engine CI` run `48664598556` (#29, `push`, `19b7a637`) and run `48664611982` (#30, `pull_request`, `19b7a637`): both `completed` / `success` (`2m17s`, all 13 verification steps passed).
  - `Core Engine CI` run `48668738116` (#34, `push`, `9d64228f`) and run `48668747949` (#35, `pull_request`, `9d64228f`): both `completed` / `success`.
  - **Post-merge `main` CI:** `Core Engine CI` run **`48670531959`** (run **#38**, `push` on `main`, `ccbd60eb91f2f70017a5044b2f464e08455bef43`, `https://github.com/LedgerWorkbench/stellar-integrity-workbench/actions/runs/48670531959`): **`completed` / `success`**; run **`48671839214`** (run **#39**, `push` on `main`, `c329f70266afd91de9a1d386c509b5bd1a690e9c`, `https://github.com/LedgerWorkbench/stellar-integrity-workbench/actions/runs/48671839214`): **`completed` / `success`** (`2m27s`, all 13 verification steps passed); and run **`48675681719`** (run **#41**, `push` on `main`, `03a45341015cfdb6acac0dc1fd2149d2ddba8a29`, `https://github.com/LedgerWorkbench/stellar-integrity-workbench/actions/runs/48675681719`): **`completed` / `success`**.
- **ADR-003 Section 17.2 Acceptance Gate Summary:**
  1. **Historical fixture inventory (6 dimensions):** Met with documented owner scope qualification (`20000000`, `25000000`, `50496895` on Pubnet; `5818357` [Op `25`], `6059628` [Op `26`] on Testnet; complete-LCM `TransactionMetaV0`/`V1` explicitly waived `2026-12-09`; raw captures stored externally per policy).
  2. **Direct XDR inspection & feature assertions:** Met (`tools/inspect-ledger-features` + direct XDR inspection across all historical captures, including `26/26` `TransactionMetaV3` in `50496895`).
  3. **All three pinned SDKs decode every selected fixture:** Met (`go-ingest` `v0.9.0`, `js-xdr` `17.4.0`, `rust-xdr` `30.0.0`).
  4. **Versioned, exhaustive canonical enum mapping table + cross-SDK tests:** Met (`internal/adapter/op_enums.go`, `adapters/js-xdr-adapter/src/op_enums.js`, `adapters/rust-xdr-adapter/src/op_enums.rs`, Go/JS & Go/Rust conformance tests).
  5. **Representative & worst-case serialized-size measurements within `1 MiB` + no silent truncation:** Met (`internal/evidence/op_budget_test.go`, calibrated `32` txs / `200` ops / `24 KiB` ceilings, worst-case 8-way mismatch `897,938` B `<= 1,048,576` B).
  6. **Cross-SDK boundary & classification tests for `decode_ledger_operations`:** Met across Go, JS, and Rust unit, boundary, conformance, and worker test suites (`13/13` Go packages + `-race`, JS `11/11`, Rust `9/9`).
  7. **Regression tests for v1 evidence bundles & v1.0.0/v2.0.0 comparison reports:** Met (`decode_ledger_meta` default preserved, legacy v2.0.0 without `comparison_context` decoded cleanly, `WriteComparisonReportV2` requires `comparison_context`).
- **PR Merge Records & Remaining Limitations:**
  - **PR #2 (`MERGED` at `819f596b5af23253417b931457ae2efd18e2c165`):** `docs/adr-003-historical-operation-conformance` → `main` (`https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/2`) — ADR-003 merged into `main`.
  - **PR #4 (`MERGED` at `ccbd60eb91f2f70017a5044b2f464e08455bef43`, `2026-12-10T23:15:07Z`):** `feat/phase9-operation-conformance` → `main` (`https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/4`) — Phase 9 Units 0–8 integrated into `main` with green `Core Engine CI` run `48670531959` (#38).
  - **PR #5 (`MERGED` at `03a45341015cfdb6acac0dc1fd2149d2ddba8a29`, `2026-12-10T23:47:10Z`):** `docs/post-merge-status-changelog-reconciliation` → `main` (`https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/5`; feature commit `ce95a9c2a2576c9541c9776b706cb7702b1c8c8e`) — post-merge status, changelog, and architecture reconciliation merged into `main` with green `Core Engine CI` run `48675681719` (#41, `https://github.com/LedgerWorkbench/stellar-integrity-workbench/actions/runs/48675681719`).
  - **PR #6 (`MERGED` at `b381e3999509d1b8504a3adc7be99497cf2bcd69`, `2026-12-10T23:58:33Z`):** `docs/post-pr5-status-reconciliation` → `main` (`https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/6`; feature commit `66f6aa8c15e33d806de301c28c9efa6b6d1a49f2`) — post-PR-5 status reconciliation merged into `main` (`Core Engine CI` run #43 `48677367232` `success`).
  - **PR #7 (`MERGED` at `c498e871e717bec03b22cd1466e995b8151a5f60`, `2026-12-11T01:03:06Z`):** `docs/unit-a-repository-hygiene` → `main` (`https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/7`) — Unit A repository hygiene and stale architecture corrections merged into `main` with green `Core Engine CI` run `48686895969` (#46, `push` on `main`, `https://github.com/LedgerWorkbench/stellar-integrity-workbench/actions/runs/48686895969`).

---

### Post-Phase-9 Hygiene & Documentation Audit — Unit A (2026-12-11 — MERGED via PR #7)

- **Merge Commit on `main`:** `c498e871e717bec03b22cd1466e995b8151a5f60` (starting `main` SHA: `b381e3999509d1b8504a3adc7be99497cf2bcd69`; [PR #7](https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/7) **MERGED** `2026-12-11T01:03:06Z`).
- **Unit A Status:** **COMPLETE & MERGED** into `main`.
- **Completed Logical Units & Commit SHAs:**
  1. **A1 (`89793c6`):** `docs/architecture/adapter-protocol.md` — documented `decode_ledger_meta` (default) and `decode_ledger_operations` (`ops-1`, linked to `operation-projection-ops1.md`), all 3 production adapters, and removed obsolete pre-Unit-5 text.
  2. **A2 (`1e2ac39`):** `docs/architecture/cross-sdk-comparison.md` — replaced two-adapter wording with selected adapter set (2–8, default 3) and distinguished `v1` vs. `ops-1` comparison scopes.
  3. **A3 (`09131d4`):** `docs/architecture/core-engine.md`, `docs/architecture/technical-architecture.md` — added historical architecture snapshot notices linking to `ARCHITECTURE.md` and `adapter-compatibility.md` while preserving historical technical content intact.
  4. **A4 (`6eb06b4`):** `.gitignore` — added exclusions for `bin/`, `artifacts/`, `*.xdr`, `*.xdr.zst`, `*.xdr.gz`, `.env`, and `book/`.
  5. **A5 (`dfb386a`):** `docs/validation/historical-fixture-inventory.md` — updated title to `Historical XDR Fixture Inventory & Direct Verification (Phase 9)` while preserving all evidence and owner waivers.
  6. **A6 (`803abd7`):** `.github/workflows/core-ci.yml` — pruned merged historical feature branches from `on.push.branches` (retaining `main`, `pull_request` on `main`, `workflow_dispatch`) and updated SHA-pinned actions to verified Node.js 24 releases (`actions/checkout` `v7.0.1` `3d3c42e5aac5ba805825da76410c181273ba90b1`, `actions/setup-go` `v7.1.0` `d8cbb8045d7f43706b9177cceb36c1f91a6644d5`).
- **Local Verification Results (not GitHub Actions CI):**
  - `git diff --check`: clean.
  - `git check-ignore -v`: all 7 new `.gitignore` patterns match target paths; legitimate source/doc paths not ignored.
  - Workflow YAML parse (`yaml.safe_load`): valid (`Core Engine CI`, job `go-core`).
  - Relative Markdown link, anchor, and duplicate-heading audit across all `28` Markdown files: `111` links, `0` broken links, `0` broken anchors, `0` duplicate headings.
  - `gofmt -l .` (`0` unformatted), `go vet ./...` (pass), JS `npm run check && npm test` (`11/11` pass), Rust `cargo fmt --check && cargo check --locked && cargo test --locked` (`9/9` pass). Zero source implementation files modified.
- **GitHub Actions CI Verification (PR #7 & `main`):**
  - `Core Engine CI` run **`48685195548`** (run **#44**, `pull_request`, `13c2d8ef`): `completed` / `success` (`3m11s`, all 13 steps passed, `0` Node.js 20 deprecation annotations).
  - `Core Engine CI` run **`48686411386`** (run **#45**, `pull_request`, `481c7acb`): `completed` / `success` (`1m27s`, all 13 steps passed, `0` annotations).
  - `Core Engine CI` run **`48686895969`** (run **#46**, `push` on `main`, `c498e871e717bec03b22cd1466e995b8151a5f60`, `https://github.com/LedgerWorkbench/stellar-integrity-workbench/actions/runs/48686895969`): **`completed` / `success`**.

---

### Post-Phase-9 Governance & Licensing — Unit B1 (2026-12-11 — MERGED via PR #8)

- **Merge Commit on `main`:** `a77f95e7c5066f6539e9291259d6dfb34f9fca4f` (starting `main` SHA: `c498e871e717bec03b22cd1466e995b8151a5f60`; feature commit `ceb48f126d76e95eb23cfb9205a5ba59f534a61e`; [PR #8](https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/8) **MERGED** `2026-12-11T04:16:53Z`).
- **GitHub Actions CI Verification:** `Core Engine CI` run #47 (`48689072386`, `pull_request`, `ceb48f12`, `1m31s`) and run #48 (`48712041738`, `push` on `main`, `a77f95e7`, `https://github.com/LedgerWorkbench/stellar-integrity-workbench/actions/runs/48712041738`) both **`completed` / `success`**. GitHub now detects `Apache License 2.0` (`spdx_id: Apache-2.0`).
- **Approved Owner Decision:** Owner explicitly approved **Apache License 2.0** (`Apache-2.0`) as the repository-wide project license.
- **Completed Unit B1 Changes:**
  - Added canonical, unmodified Apache License 2.0 text at root [`LICENSE`](LICENSE) (`202` lines, `11,358` bytes, SHA-256 `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`, no invented copyright holder or year).
  - Preserved `license = "Apache-2.0"` in `adapters/rust-xdr-adapter/Cargo.toml` and added `"license": "Apache-2.0"` to `adapters/js-xdr-adapter/package.json` (preserving `"private": true`, `package-lock.json`, and all third-party dependency licenses untouched).
  - Audited all tracked Markdown and config files and confirmed zero contradictory project-license claims (external AWS Public Blockchain `MIT-0` dataset references remain clearly scoped to dataset provenance).
  - Reconciled `PROJECT-STATUS.md` for PR #7 merge (`c498e871e717bec03b22cd1466e995b8151a5f60`, CI run #46 `48686895969`).
- **Local Verification Results (not GitHub Actions CI):**
  - `git diff --check` (clean), Markdown link check (`57/57` valid), JS `npm ci && npm run check && npm test` (`11/11` passed), Rust `cargo fmt --check && cargo check --locked && cargo test --locked` (`9/9` passed), `gofmt -l .` (`0` unformatted), `go vet ./...` (pass). Zero implementation source files or dependency versions changed.

---

### Post-Phase-9 Governance Audit — Unit B2 (2026-12-11 — MERGED via PR #9)

- **Merge Commit on `main`:** `cf5b462ee7ad5a0734a180b43a06c9931f56cb7f` (starting `main` SHA: `a77f95e7c5066f6539e9291259d6dfb34f9fca4f`; feature commits `694a7716` & `444b3297`; [PR #9](https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/9) **MERGED** `2026-12-11T06:17:11Z`).
- **GitHub Actions CI Verification:** `Core Engine CI` run #50 (`48726608356`, `pull_request`, `444b3297`, `1m31s`) and run #51 (`48727111821`, `push` on `main`, `cf5b462e`, `https://github.com/LedgerWorkbench/stellar-integrity-workbench/actions/runs/48727111821`) both **`completed` / `success`**.
- **Unit B2 Status:** **COMPLETE & MERGED** into `main` (read-only audit; zero GitHub settings changed).
- **Deliverable:** Added [`docs/governance/governance-audit.md`](docs/governance/governance-audit.md) documenting live GitHub REST API findings (`main` branch protection `404`, `rulesets: []`, exact CI check name `Go Core Verification`, repository metadata, and missing `.github/` templates / `CODE_OF_CONDUCT.md`) with severity-rated recommendations (`G-1`..`G-6`).
- **Unresolved Owner Decisions (Required Before Applying Governance Settings/Templates):**
  1. `main` branch protection / ruleset configuration (PRs required, check `Go Core Verification`, force-push/deletion block, approval count / admin bypass).
  2. Repository description, topics, disabling unused Wiki, and optional `delete_branch_on_merge`.
  3. Whether to add `.github/` issue/PR templates and `CODE_OF_CONDUCT.md`.

---

### Post-Phase-9 Documentation — Unit C: README Redesign (2026-12-11 — MERGED via PR #10)

- **Merge Commit on `main`:** `61d6cf8db6461ff7d7b8df702ecdd83eceaba279` (starting `main` SHA: `cf5b462ee7ad5a0734a180b43a06c9931f56cb7f`; [PR #10](https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/10) **MERGED**).
- **GitHub Actions CI Verification:** `Core Engine CI` run #53 (`48729091425`, `push` on `main`, `61d6cf8d`, `https://github.com/LedgerWorkbench/stellar-integrity-workbench/actions/runs/48729091425`) **`completed` / `success`**.
- **Unit C Status:** **COMPLETE & MERGED** into `main`.
- **Changes Made:**
  - Redesigned [`README.md`](README.md) with verified `Core Engine CI` and `Apache-2.0` badges, clear scope boundaries, 3-adapter capability matrix (`go-ingest`, `js-xdr`, `rust-xdr`, `v1` & `ops-1`), Mermaid architecture overview, repository structure, verified installation/build/CLI usage/test commands, grouped documentation index, security model & isolation limits, explicit known limitations (external fixtures, Pubnet vs. Testnet distinction, owner-approved `TransactionMetaV0`/`V1` complete-LCM waiver), contributing, licence, and project status sections.
  - Reconciled `PROJECT-STATUS.md` for PR #9 merge (`cf5b462e`, CI run #51 `48727111821`).

---

### Post-Phase-9 Documentation — Unit D: mdBook & GitHub Pages (2026-12-11 — MERGED via PR #11)

- **Starting `main` SHA:** `61d6cf8db6461ff7d7b8df702ecdd83eceaba279` (PR #10 merged).
- **Merge Commit on `main`:** `a54b3e41d07b9834ca98a8e34738f6a4ddeabefd` ([PR #11](https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/11), head commit `28e3878ac54a1bce8a54b8faca90a2d00ad93e40`; merged `2026-12-11T06:44:16Z`).
- **Unit D Status:** **COMPLETE & MERGED** into `main`; GitHub Pages is enabled and the mdBook site is published at [https://ledgerworkbench.github.io/stellar-integrity-workbench/](https://ledgerworkbench.github.io/stellar-integrity-workbench/).
- **GitHub Actions Evidence:** Documentation workflow run #2 (`48730658534`) completed successfully, including build, Pages artifact upload, and deployment. Deploy job logs confirm deployment of `a54b3e41d07b9834ca98a8e34738f6a4ddeabefd` and report success. Core Engine CI run #55 (`48730658612`) also completed successfully.
- **Changes Made:**
  - Added [`book.toml`](book.toml) (`src = "docs"`, `build-dir = "book"`, `create-missing = false`; `book/` already excluded in `.gitignore`).
  - Added [`docs/introduction.md`](docs/introduction.md) as the book landing page linking to canonical repository root files (`README.md`, `ARCHITECTURE.md`, `SECURITY.md`, `CONTRIBUTING.md`, `PROJECT-STATUS.md`, `CHANGELOG.md`, `LICENSE`) without duplicating them.
  - Added [`docs/SUMMARY.md`](docs/SUMMARY.md) indexing all `21` existing `docs/**/*.md` pages under *Architecture*, *Architecture Decision Records*, *Policies & Governance*, and *Validation & Provenance* with zero empty chapters.
  - Added [`.github/workflows/docs.yml`](.github/workflows/docs.yml) (`Documentation (mdBook)`): pinned `mdBook v0.5.4` verified by SHA-256 (`3f28de05dafca9d0f2eab99c662116b0e37b89b1d96a08f8f430b9eeae958cd7`), SHA-pinned official actions (`actions/checkout` `v7.0.1`, `actions/configure-pages` `v6.0.0`, `actions/upload-pages-artifact` `v5.0.0`, `actions/deploy-pages` `v5.0.1`), least-privilege top-level `permissions: contents: read` with `pages: write` and `id-token: write` scoped strictly to the `deploy` job; `pull_request` runs build and validate only and never deploy.
- **Local Verification Results (not GitHub Actions CI):**
  - Local `mdbook build` (`mdbook v0.5.4`): exit `0`, zero warnings/errors, `57` generated files including `book/index.html`; `book/` ignored by `git status`.
  - Clean-checkout `mdbook build` in temporary clone (`/tmp/unitd_mdbook_clean`, subsequently removed): exit `0`, `57` files, `book/index.html` present, `git status --short` clean.
  - `SUMMARY.md` completeness & relative link check: `21/21` `docs/**/*.md` files indexed, `0` missing, `0` broken targets.
  - Workflow YAML parse (`yaml.safe_load`): valid (`Documentation (mdBook)`, jobs `build`, `deploy`).
- **Documentation badge:** Merged via [PR #12](https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/12) (`b76b362a3435893ecd9fc3ba90b95fae2bf0620a`, `Core Engine CI` run #57 `48731837435` `completed` / `success`); README displays the `Documentation` workflow badge linked directly to the published mdBook site.

---

### Post-Phase-9 Governance Implementation — Unit B2 Follow-Up (2026-12-11 — MERGED via PR #13)

- **Merge Commit on `main`:** `7a09595f712a57c941cd341f9585efba3b9064f3` (starting `main` SHA: `b76b362a3435893ecd9fc3ba90b95fae2bf0620a`; feature commits `c05dd9cca444e00c86c4f2c36971f109e7455ddb` and `d7a9891461dcae5e1cf929134ea9d1c4f0bf541c`; [PR #13](https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/13) **MERGED**).
- **Unit B2 Follow-Up Status:** **COMPLETE & MERGED** into `main` (GitHub Community Profile health: `100%`; remote PR branch automatically deleted by `delete_branch_on_merge: true`).
- **GitHub Actions CI Verification:**
  - `Core Engine CI` run #58 (`48733506269`, `pull_request`, `d7a98914`, `https://github.com/LedgerWorkbench/stellar-integrity-workbench/actions/runs/48733506269`): **`completed` / `success`**.
  - `Core Engine CI` run #59 (`48734225670`, `push` on `main`, `7a09595f712a57c941cd341f9585efba3b9064f3`, `https://github.com/LedgerWorkbench/stellar-integrity-workbench/actions/runs/48734225670`): **`completed` / `success`**.
- **Applied GitHub Repository Settings & Ruleset (Owner-Approved, Verified via GitHub REST API):**
  - **`main` Branch Ruleset (`Protect main`, ID `29261518`, `enforcement: active`, `refs/heads/main`):**
    - Blocks branch deletion (`deletion`) and force-pushes (`non_fast_forward`).
    - Requires pull requests before merging (`pull_request`, `required_approving_review_count: 0` for sole-maintainer workflow).
    - Requires status check `Go Core Verification` (`integration_id: 15368`, `github-actions`).
    - Retains Repository Admin bypass (`actor_id: 5`, `actor_type: RepositoryRole`, `bypass_mode: always`).
  - **Repository Metadata:** Description set to `"Local-first cross-SDK conformance and regression replay workbench for Stellar LedgerCloseMeta XDR."`; topics set to `stellar`, `xdr`, `conformance`, `go`, `rust`, `nodejs`.
  - **Repository Settings:** Unused Wiki disabled (`has_wiki: false`); automatic branch deletion after PR merge enabled (`delete_branch_on_merge: true`). Unrelated settings left untouched.
- **Community Health Files Merged (Commit `c05dd9cca444e00c86c4f2c36971f109e7455ddb`):**
  - [`CODE_OF_CONDUCT.md`](CODE_OF_CONDUCT.md) — Contributor Covenant v2.1 aligned with `SECURITY.md` and `LedgerWorkbench` maintainer contact.
  - [`.github/PULL_REQUEST_TEMPLATE.md`](.github/PULL_REQUEST_TEMPLATE.md) — Lightweight PR template aligned with `CONTRIBUTING.md` validation commands and security boundaries.
  - [`.github/ISSUE_TEMPLATE/config.yml`](.github/ISSUE_TEMPLATE/config.yml) — Routes security vulnerability reports to GitHub Security Advisories per `SECURITY.md`.
  - [`.github/ISSUE_TEMPLATE/bug_report.md`](.github/ISSUE_TEMPLATE/bug_report.md) and [`.github/ISSUE_TEMPLATE/feature_request.md`](.github/ISSUE_TEMPLATE/feature_request.md) — Lightweight issue templates.
- **Local Verification Results (not GitHub Actions CI):**
  - Live GitHub REST API read-back verified `description`, `topics`, `has_wiki: false`, `delete_branch_on_merge: true`, and ruleset `29261518` rules and bypass actors.
  - YAML validation of `.github/ISSUE_TEMPLATE/config.yml` and issue template frontmatter: PASS.
  - Relative Markdown link check across all new files: PASS.
  - `git diff --check`: clean. Zero implementation files modified.
- **Current Reconciled Program State:**
  - All approved implementation phases (**Phases 6–9**, including Phase 9 Units 0–8) and post-phase governance/documentation workstreams (**Units A, B1, B2, C, and D**, plus PR #12 and PR #13) are **complete and merged into `main`**.
  - Published documentation site verified live at [https://ledgerworkbench.github.io/stellar-integrity-workbench/](https://ledgerworkbench.github.io/stellar-integrity-workbench/).
- **Remaining Limitations:**
  - Technical/isolation boundaries remain as documented in Section 5, `SECURITY.md`, and `docs/validation/unit7-scope-decision.md` (no independent security audit, no OS container/cgroup/network-namespace isolation, external historical fixtures, passphrase-free `ops-1` boundary, and owner-approved `TransactionMetaV0`/`V1` complete-LCM waiver).
  - Governance limitations: `required_approving_review_count` is intentionally `0` while operating as a sole maintainer (raise to `>= 1` when additional maintainers join); `CODE_OF_CONDUCT.md` directs conduct reports to `LedgerWorkbench` maintainers on GitHub (`https://github.com/LedgerWorkbench`) because no dedicated project email address is configured.
- **Exact Next Approved Task:** **No additional implementation phases or units are currently approved. PR #14 is merged; any new implementation phase, feature, or workstream requires explicit owner authorization.**

---

### Final Documentation Reconciliation — PR #14 (2026-12-11 — MERGED)

- **Merge Commit on `main`:** `a5a980c8d30423a26f35518ea525470d33cc9307` ([PR #14](https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/14), head `e5ff13be812100113a0fe8c1b7beb9afab5c7a46`; merged `2026-12-11T07:35:12Z`).
- **PR #14 Scope:** Documentation-only reconciliation across `PROJECT-STATUS.md`, `README.md`, and `docs/introduction.md`; no implementation files changed.
- **Follow-up correction:** Commit `e5ff13be812100113a0fe8c1b7beb9afab5c7a46` removed the unsafe `rm -f lcm_65695102.xdr` from the README extraction example. The example now preserves the extractor's `O_EXCL` no-overwrite behavior.
- **Post-merge GitHub Actions verification on merge commit `a5a980c8d30423a26f35518ea525470d33cc9307`:**
  - `Core Engine CI` run #62 (`48737550154`, `push`): **`completed` / `success`**.
  - `Documentation (mdBook)` run #5 (`48737550632`, `push`): **`completed` / `success`**.
- **Repository state:** GitHub `refs/heads/main` independently verified at `a5a980c8d30423a26f35518ea525470d33cc9307`; PR #14 state `closed`, `merged: true`.
- **GitHub Pages deployment:** Documentation workflow run #5 (`48737550632`) completed successfully; both `Build mdBook` and `Deploy to GitHub Pages` jobs completed with `success`.
- **Post-PR-14 Status Reconciliation:** Merged via [PR #15](https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/15) (`1a4b2ff8af18d08363ac848abb8c6aaa5df6f338`).

---

### ADR-003 Evidence Reconciliation — Issue #16 (2026-12-11, branch `docs/reconcile-adr-003-evidence`)

- **Starting `main` SHA:** `1a4b2ff8af18d08363ac848abb8c6aaa5df6f338` (PR #15 merged).
- **Tracked Issue:** [#16](https://github.com/LedgerWorkbench/stellar-integrity-workbench/issues/16) (`Reconcile ADR-003 historical evidence matrix with the completed Phase 9 implementation`).
- **Changes Made (Documentation Only):**
  - Reconciled [`docs/architecture/adr-003-historical-protocol-regression-and-operation-level-conformance.md`](docs/architecture/adr-003-historical-protocol-regression-and-operation-level-conformance.md) Section 2, Section 7, Section 8.1 (six-dimension historical evidence matrix and Ledger `65695102` note), Section 11 (Unit 2 calibrated `ops-1` limits: `32` `tx_processing`, `200` ops, `24,576` B), Section 17.2 (as-built gate status), Section 18 (resolved design-time open questions), and Section 19 (references) against `docs/validation/historical-fixture-inventory.md`, `docs/validation/unit7-scope-decision.md`, and `docs/architecture/operation-projection-ops1.md`.
  - Preserved all accepted design-time architecture decisions, dated chronology, Pubnet vs. Testnet distinctions, outer `LedgerCloseMeta` vs. nested `TransactionMeta` distinctions, operator-reported vs. independently reproduced evidence provenance, external fixture storage policy, and the owner-approved `TransactionMetaV0`/`V1` complete-LCM waiver (`2026-12-09`).
- **Local Verification Results (not GitHub Actions CI):**
  - `mdbook build` (`mdbook v0.5.4`): exit `0`, zero warnings/errors, `book/index.html` generated (`book/` removed afterward).
  - Markdown link & consistency checks across modified files: PASS.
  - `git diff --check`: clean. Zero implementation files modified.
- **Unresolved Issues / Preserved Limitations:**
  - Issue #16 remains open until this PR is reviewed and merged.
  - All documented Phase 9 limitations remain unchanged (external historical fixtures, owner-approved complete-LCM `TransactionMetaV0`/`V1` waiver with deferred per-transaction alternative, Pubnet vs. Testnet Op `25`/`26` scope, and operator-reported SCP checkpoint verification with temporary-artifact loss).
- **Exact Next Task:** **Owner review and merge of the Issue #16 ADR-003 reconciliation PR (`docs/reconcile-adr-003-evidence`).**


---

## Current Status Reconciliation & Playbook v2.1 Audit — 2026-12-11

**Audit baseline:** `main` at `3be42b5bd7141c56a679e90613d79406fea581e5`. This section supersedes earlier statements in this file that PR #24 is awaiting review, Issue #16 remains open, or PR #14 is the latest completed reconciliation. Earlier entries are retained as historical records.

### Latest merged work and verification

- **PR #24 — ADR-003 historical evidence reconciliation:** merged to `main` at `4071cdf946b3f1020986c44819584d36dd88d3bc`.
- **PR #25 — Require documentation builds in pull-request verification:** merged to `main` at `3be42b5bd7141c56a679e90613d79406fea581e5`.
  - Corrected the mdBook invocation to execute the checksum-verified binary directly within the same CI step.
  - Added the documentation build gate to Core Engine CI for pull requests; the separate documentation workflow remains responsible for publication on push/manual dispatch.
- **GitHub Actions evidence:**
  - Core Engine CI PR verification run **#69** (`48744741225`): `completed / success`; includes the required mdBook build.
  - Core Engine CI push run **#70** (`48745075661`): `completed / success` on current `main`.
  - Documentation workflow run **#8** (`48745075692`): `completed / success`; build and Pages deployment jobs succeeded.
- **Current repository state:** default branch `main`; current HEAD `3be42b5bd7141c56a679e90613d79406fea581e5`; no open pull requests or open issues were returned by the repository queries performed for this reconciliation.
- **Issue disposition:** Issues #16, #17 and #18 are closed with `not_planned` disposition. Related duplicate/follow-up issues #19–#23 are also closed. PR #24 completed the ADR-003 reconciliation despite Issue #16's closure. Do not reopen or create replacement issues without explicit owner authorization.

### Playbook v2.1 audit

**Overall assessment: CONDITIONAL.** The bounded, read-only audit found no critical functional blocker in the reviewed evidence. It does not establish final release readiness, independent security certification, or a third-party review.

| Area | Assessment | Evidence gap or qualification |
|---|---|---|
| Intake, problem and originality | Conditional | Product boundaries are documented; dated comparator analysis and empirical user validation are not established by the reviewed repository evidence. |
| Technology and feasibility | Partial | Toolchains and dependencies are pinned and compatibility is documented; tested platform scope and a dated dependency-security review need clearer evidence. |
| Critical experiments | Pass | Tests cover malformed inputs, timeouts, cancellation and resource limits. |
| Architecture and contracts | Pass | Architecture, ADRs, schemas, trust boundaries and limitations are documented. |
| Minimal implementation | Pass | The CLI performs local replay, comparison and evidence generation. |
| Integration and parity | Pass | Three adapters and historical conformance evidence are documented. |
| Testing, security and reproducibility | Partial | CI coverage is substantial; no independent security audit has been performed, and a current comprehensive dependency-vulnerability review was not established in this audit. |
| Testnet/live external proof | Not applicable | This is an offline, read-only workbench, not a deployed transaction or payment product. Historical network inputs are not live deployment claims. |
| Distribution and installation | Partial | Fresh-checkout build evidence exists; a complete first-user CLI journey was not independently replayed as part of this audit. |
| Documentation and demonstration | Pass | README and mdBook documentation are present; current documentation build and Pages deployment runs succeeded. |
| GitHub governance | Partial | PR and CI controls are active; the current ruleset does not require independent approval or conversation resolution. This is consistent with the recorded solo-maintainer posture, but not external-contributor review enforcement. |
| Final audit and freeze | In progress | This read-only audit is complete; a separate release-readiness review and final freeze have not been authorized or completed. |
| Maintenance and contributor runway | Pass | No open issues or PRs were found in the repository queries; no artificial task quota is proposed. |

### Findings and boundaries

1. **Status-document drift:** corrected in this reconciliation. The prior top-level baseline and final next-task statement were stale after PRs #24 and #25.
2. **Contributor review posture:** the active `Protect main` ruleset (ID `29261518`) requires a PR and the `Go Core Verification` status check, and blocks deletion and force-push. It currently has `required_approving_review_count: 0` and does not require conversation resolution or stale-review dismissal. This is a solo-maintainer configuration, not independent review enforcement. No settings were changed.
3. **Differentiation evidence:** a dated comparator matrix covering closest tools, overlap, distinctions and substantiated originality claims is not yet present in the reviewed evidence.
4. **Dependency-security evidence:** pinned dependencies and Go module integrity checks exist, but this audit did not establish a current, comprehensive vulnerability-review record. GitHub security-alert/code-scanning state was not verified through the available API access. Do not interpret this as evidence that alerts are absent. No Dependabot configuration is proposed.
5. **Claim traceability:** evidence is distributed across ADR-003, the fixture inventory, validation records and project status. A concise claim ledger linking material public claims to revision, source, verification date, evidence status and limitations would improve reviewability.
6. **Security assurance:** `SECURITY.md` accurately states that no independent security audit has been performed. This audit does not change that statement or imply certification.

### Audit scope and decisions

- Read-only review of repository `main`, relevant documentation, GitHub repository metadata, ruleset details and available workflow evidence.
- No source code, GitHub settings, issue state, PR state, branch protection, or deployment configuration was changed during the audit.
- No new issue was created and no closed issue was reopened.
- No additional implementation phase, dashboard, smart contract, wallet UI, payment flow, or paid hosting is required by this audit.
- The project remains a local-first, offline-capable CLI/workbench with the documented isolation and evidence limitations.

### Exact next task

**Next bounded documentation unit:** prepare a dated evidence-completion package containing (a) a focused comparator assessment, (b) a dependency review record using the repository's existing dependency inventory and security policy, and (c) a claim-to-evidence ledger. Keep it documentation-only unless that review discovers a concrete defect requiring separate authorization. Do not change GitHub governance settings or claim release readiness. This next unit is a recommendation, not authorization for additional implementation scope.

### Unresolved issues

- No independent security audit.
- No dated comparator assessment or consolidated claim ledger.
- No current comprehensive dependency-vulnerability review record established by this audit.
- Independent review is not enforced by the current solo-maintainer ruleset.
- A separate release-readiness review/final freeze remains outstanding and requires explicit owner authorization.


---

## PR #26 Merge Reconciliation — 2026-12-11

- **PR #26:** [Reconcile project status and record Playbook v2.1 audit](https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/26) — **MERGED** at `2026-12-11T08:38:10Z`.
- **Merge commit on `main`:** `f9b8d85fb40fe10dfe864c5a179f6bd6c73fd5d1`.
- **Feature commit:** `daf769052117b36e0fc103fb05073fe870d37578`.
- **Scope:** documentation-only update to `PROJECT-STATUS.md`; one file changed, 70 additions and one deletion. It records the current status reconciliation and bounded Playbook v2.1 audit.
- **Post-merge verification:** Core Engine CI run **#72** (`48746604422`) was observed as `in_progress` immediately after merge. No success/failure result is recorded here until GitHub reports a completed conclusion.
- **Repository baseline:** GitHub's recent commit listing identifies `f9b8d85fb40fe10dfe864c5a179f6bd6c73fd5d1` as the latest commit on the repository at this reconciliation.
- **Completed next task:** the bounded evidence-completion package was prepared, reviewed and merged as PR #28. See the section below.


---

## Evidence Completion Package — 2026-12-11 (Prepared on `docs/evidence-completion-package`)

- **Starting `main` baseline:** `3d41b0e4b2f26be5c709d43fdc28a58faa8fad5d` (PR #27 merged).
- **Authorization:** Owner explicitly authorized this bounded documentation-only package on 2026-12-11.
- **Scope:** Dated comparator assessment, dependency inventory/security review record, and claim-to-evidence ledger in [`docs/governance/evidence-completion-2026-12-11.md`](docs/governance/evidence-completion-2026-12-11.md).
- **Comparator conclusion:** XDRProof and ShapeCov are material, close comparators. Their public repositories describe broader corpus, multi-SDK conformance, and indexer-replay/linter capabilities. The project must not claim to be unique or first. The defensible positioning is a narrower local-first CLI for deterministic three-adapter semantic-projection comparison, bounded execution, provenance controls and immutable evidence bundles. Comparator metrics are attributed to comparator documentation and were not independently reproduced.
- **Dependency review conclusion:** Manifests and lockfiles are pinned; CI verifies dependency integrity/lockfile use (`go mod verify`, `npm ci`, Cargo `--locked`). A limited public-advisory spot-check found locked `follow-redirects@1.16.3` and `form-data@4.0.6` at or beyond the cited fixed versions. **A complete vulnerability scan of every resolved dependency was not executed.** GitHub Dependabot/code-scanning alert state could not be read through the available connector. No vulnerability-free conclusion is made. No Dependabot or GitHub setting was enabled or changed.
- **Claim ledger:** Material README/security/architecture claims are mapped to repository evidence, revision, scope and limitations. Historical raw XDR fixtures remain external to Git as required by policy.
- **Verification boundary:** Documentation/evidence review only. No source code, dependency versions, security configuration, rulesets, issue state or deployment settings changed. No new test pass is claimed.
- **CI context:** PR #27 Core Engine CI run #73 (`48746763755`) completed successfully. Post-merge Core Engine CI run #74 (`48747140509`) was observed `in_progress`; record its final result only after GitHub reports a completed conclusion.
- **Unresolved:** Full Go/npm/Cargo vulnerability scans; current GitHub security-alert state; independent security audit; independent review enforcement; final release-readiness review/freeze.
- **Next task after PR #28:** complete a full, version-aware dependency vulnerability scan across Go, npm and Cargo, preserving machine-readable results and exact tool/data-source versions. This is separate from the documentation package; do not change dependencies or CI until findings are triaged and separately approved.


### Subsequent CI Reconciliation — 2026-12-11

- **Core Engine CI run #74** (`48747140509`) for PR #27 merge commit `3d41b0e4b2f26be5c709d43fdc28a58faa8fad5d`: **completed / success**.
- This result became available after the evidence-completion package commit was prepared. It supersedes the earlier observation that run #74 was still in progress.
- This CI result verifies the PR #27 merge commit, not the evidence-completion branch.


---

## PR #28 Merge Reconciliation — 2026-12-11

- **PR #28:** [Document comparator, dependency and claim evidence](https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/28) — **MERGED** at `2026-12-11T08:49:07Z`.
- **Merge commit / current `main` baseline:** `15e016eb2368f8a2134f6d589ce6cc1f9547d88d`.
- **Feature commits:** `371110690fef89581a55fc7d8c7a82e2d19ce5cd` (evidence package) and `9ea3b54125894aba30e218cf9f6d6589f6c54995` (status reconciliation).
- **Files:** `docs/governance/evidence-completion-2026-12-11.md`, `docs/SUMMARY.md`, and `PROJECT-STATUS.md`.
- **PR verification:** Core Engine CI run #75 (`48747823243`) completed successfully. This is the PR verification result.
- **Post-merge workflows:** Core Engine CI run #76 (`48748272300`) and Documentation workflow run #9 (`48748272212`) were observed in progress at this reconciliation. Record final outcomes only after GitHub reports completion.
- **Next task:** perform a full, version-aware dependency vulnerability scan across Go, npm and Cargo. Capture machine-readable outputs, tool versions, exact commit, scan timestamp and exit status; triage each finding. This scan is read-only. Any dependency remediation, CI integration, security-setting changes or Dependabot configuration requires separate owner approval.
- **Unresolved:** independent security audit; independent review enforcement; final release-readiness review/freeze.


---

## Dependency Vulnerability Remediation — 2026-12-11

- **Scope:** Owner-authorized dependency remediation on `security/dependency-vulnerability-remediation`, opened as [PR #30](https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/30) against `main`.
- **Base:** `main` at `e1d712fc593529d65a9815fdad7bb726cd39407c`.
- **Feature commits:**
  - `72de8cd2968b77cdc9f1504146b3ed2eab9c31a3` — pin Core Engine CI to Go 1.25.13.
  - `c5dabf5a00cee6c37fb7ce6b1beaf72953fc75b7` — update `github.com/klauspost/compress` to v1.20.2.
  - `a3ad84337a52dc375a57eeedfd8d809bf6543128` — update Rust `serde` family to 1.0.230 and `serde_json` to 1.0.157.
  - `20a7bd82312bbf39bd063470d9f9659c701163ea` — commit `go.sum` and `adapters/rust-xdr-adapter/Cargo.lock`.
- **Files changed:** `.github/workflows/core-ci.yml`, `go.mod`, `go.sum`, `adapters/rust-xdr-adapter/Cargo.toml`, and `adapters/rust-xdr-adapter/Cargo.lock`.
- **Dependency boundaries preserved:** `github.com/stellar/go-stellar-sdk` and `stellar-xdr = "=30.0.0"` remain pinned; no Dependabot or GitHub security-setting changes were made.
- **Locally reported Go verification:** Go 1.25.13; `go mod verify` passed; `go test ./... -count=1` passed; `go test -race ./... -count=1` passed.
- **Go vulnerability scan:** `govulncheck -show verbose ./...` returned exit code 3. It reported one standard-library finding, `GO-2026-6604` (Windows-specific), zero vulnerabilities in called imported packages, and 20 vulnerabilities in required modules that the scan did not find the code calling. Do not describe the complete Go dependency graph as vulnerability-free. The CI runner configured in this repository is Ubuntu 24.04; the Windows finding remains recorded as a platform limitation.
- **Locally reported Rust verification:** `cargo fmt --check`, `cargo check --locked`, `cargo test --locked` (9 passed), and `cargo build --release --locked` passed. `cargo audit --json` returned exit code 0 and reported 0 vulnerabilities across 36 locked crate dependencies.
- **Not yet verified:** npm audit and a full OSV-Scanner pass were not completed or recorded. The earlier npm audit result was from a prior baseline and is not evidence for this remediation head.
- **Pull request / CI:** PR #30 is open and not merged. Core Engine CI run #79 (`48785721545`) was observed in progress for head `20a7bd82312bbf39bd063470d9f9659c701163ea`; no success/failure conclusion is claimed here. The status-document update will produce a new PR head and CI run.
- **Exact next task:** complete npm audit and assess whether OSV-Scanner can be installed/run; retain tool versions, exact commit, scan timestamp, machine-readable outputs and exit codes. Then reconcile the final scan record and verify the latest PR CI conclusion.
- **Unresolved:** Windows-only Go standard-library advisory `GO-2026-6604`; 20 Go module advisories not found on called code paths; npm and OSV scan evidence; independent security audit; independent review enforcement; final release-readiness review/freeze.
- **Merge status:** no merge performed or authorized.

---

## PR #30 Merge Reconciliation — 2026-12-11

- **PR #30:** [Remediate Go and Rust dependency advisories](https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/30) — **MERGED** at `2026-12-11T12:51:53Z`.
- **Merge commit / new `main` baseline:** `570ba5f9db86065c94f903402bbc4edeb11c3be3`.
- **Feature branch:** `security/dependency-vulnerability-remediation`; GitHub no longer exposes the branch after merge (consistent with repository delete-branch-on-merge setting).
- **PR verification:** Core Engine CI run #80 (`48785827432`) for feature head `ae6ccaed0fd0c479c01e5c587e662de0e62251cb` completed successfully. The `Go Core Verification` job and its Go, JavaScript adapter, Rust adapter, test, race-test and mdBook steps all reported success.
- **Post-merge verification:** Core Engine CI run #81 (`48786385483`) for merge commit `570ba5f9db86065c94f903402bbc4edeb11c3be3` was in progress when this reconciliation was written. Do not claim post-merge CI success until GitHub reports a completed conclusion.
- **Dependency changes merged:** Go toolchain baseline pinned to 1.25.13; `github.com/klauspost/compress` updated to v1.20.2; Rust `serde` family updated to 1.0.230 and `serde_json` to 1.0.157. Existing Stellar SDK/XDR pins were preserved.
- **Outstanding scan evidence:** npm audit has not yet completed. The first attempt was run from the repository root and returned `ENOLOCK` because the npm project is located at `adapters/js-xdr-adapter/`. That directory contains both `package.json` and `package-lock.json`; rerun the audit there. Do not interpret the failed root-level attempt or its empty parsed count as zero vulnerabilities.
- **OSV-Scanner:** a complete OSV-Scanner pass remains unverified.
- **Exact next task:** run `npm audit --json` from `adapters/js-xdr-adapter/` on the merged `main` baseline, preserving exact commit, UTC timestamp, npm/Node versions, JSON output and exit code. Then assess a read-only OSV-Scanner pass and reconcile its results.
- **Unresolved:** Go standard-library Windows-specific advisory `GO-2026-6604`; 20 Go module advisories not identified on called code paths by govulncheck; npm and OSV scan evidence; independent security audit; independent review enforcement; final release-readiness review/freeze.
- **Merge status:** PR #30 is merged. This does not close the broader dependency-review or release-readiness work.

### npm Audit Result and Post-Merge CI Reconciliation — 2026-12-11

- **User-reported npm audit:** `npm audit --json` executed from `adapters/js-xdr-adapter/` with npm 11.19.0 and Node v24.21.0. Exit code: **0**. Reported counts: info 0, low 0, moderate 0, high 0, critical 0, total 0.
- **Scan revision:** local command output identifies HEAD `20a7bd82312bbf39bd063470d9f9659c701163ea`. This is an earlier feature-branch commit, not the merged `main` HEAD. The attempted `git pull` failed because the remote feature branch had been deleted after PR #30 merged; this is expected under the repository's delete-branch-on-merge setting.
- **Applicability to merged main:** GitHub file-blob verification confirms that both `adapters/js-xdr-adapter/package.json` and `adapters/js-xdr-adapter/package-lock.json` are byte-identical at scan revision `20a7bd82312bbf39bd063470d9f9659c701163ea` and current `main`. Therefore the reported npm dependency audit covers the same locked JavaScript dependency tree present on main, although the scan itself was not run at the final main commit.
- **Current main at reconciliation:** `a70df09fe3104ab03dab8677811bdc01adeedcdb` (includes PR #30 merge and this progress record update).
- **Post-merge Core Engine CI run #81** (`48786385483`) for merge commit `570ba5f9db86065c94f903402bbc4edeb11c3be3`: **completed / cancelled**. This is not a test failure and is not a successful post-merge verification. PR verification run #80 remains completed / success for the merged feature head.
- **Exact next task:** repeat Go package-closure and `govulncheck` analysis with the CI-pinned Go 1.25.13 toolchain, then assess the remaining standard-library advisory and module-level findings against supported build tags/platforms. Do not change dependencies without a finding-specific compatibility and reachability assessment.
- **Unresolved:** Go standard-library Windows-specific advisory `GO-2026-6604`; Go module advisories present in the OSV module inventory but not observed in the tested application package closures; independent security audit; independent review enforcement; final release-readiness review/freeze.


---

## Full Dependency Scan and Reachability Reconciliation — 2026-12-11

- **Scan baseline:** `main` at `3ce4e3219c8fcdaf829be51b28fe32eee47bb94e`. The read-only OSV-Scanner source scan was run from the repository root at `2026-12-11T13:16:11Z`.
- **OSV-Scanner:** version `2.7.1`; `osv-scalibr 0.5.3`; release binary SHA-256 was verified by the operator before execution. Command:
  ```sh
  /tmp/osv-scanner scan source -r . --all-vulns --all-packages --format json --output-file /tmp/stellar-osv-scan-main.json
  ```
  Exit code: **1** (scan completed with reportable findings; not a scanner execution failure). The JSON report was written to the operator's local `/tmp` path; it is not committed to this repository.
- **Package inventory:** npm lockfile 41 packages; Cargo.lock 36 packages; Go module graph 97 packages; **174 packages total**.
- **npm:** OSV scan reported no vulnerabilities in the 41-package npm lockfile. Independently, a fresh `npm audit` was run from `adapters/js-xdr-adapter/` on the same `main` revision `3ce4e3219c8fcdaf829be51b28fe32eee47bb94e` and reported **0 vulnerabilities**. The fresh run's npm/Node versions were not captured, so no version claim is made here.
- **Rust:** OSV scan reported no vulnerabilities in the 36-package Cargo.lock. The separately reported `cargo audit --json` used cargo-audit `0.22.2` and returned exit code **0**, with **0 vulnerabilities** across 36 locked crates. The operator also reported successful `cargo fmt --check`, `cargo check --locked`, `cargo test --locked` (9 passed), and `cargo build --release --locked`; these are user-reported local results, not a new CI run.
- **Go OSV module inventory:** reportable advisory IDs were recorded for modules present in `go.mod`:
  - `github.com/aws/aws-sdk-go@v1.45.27`: `GO-2022-0635`, `GO-2022-0646`. The captured fixed-range summary did not establish a fixed version; no upgrade is proposed from this record.
  - `github.com/go-jose/go-jose/v4@v4.1.4`: `GO-2026-6810`, `GO-2026-6811`, `GO-2026-6812`, `GO-2026-6813`; the reported fixed versions are 4.1.6 for 6810 and 4.1.5 for 6811–6813.
  - `go.opentelemetry.io/otel@v1.44.0`: `GO-2026-6975`, reported fixed in 1.47.0.
  - `go.opentelemetry.io/otel/sdk@v1.44.0`: `GO-2026-6505` (reported fixed in 1.45.0) and `GO-2026-6974` (reported fixed in 1.47.0). The 6974 advisory also appears against `otel/trace`; this is a repeated package/module record, not a distinct advisory ID.
  - `golang.org/x/crypto@v0.55.0`: `GO-2026-5932`, `GO-2026-6354`, `GO-2026-6355`. The SSH advisories 6354/6355 are reported fixed in 0.56.0. The OpenPGP advisory 5932 has a special pseudo-version fix entry in the captured metadata; its applicability and remediation require separate review.
  - `golang.org/x/net@v0.58.0`: `GO-2026-6603`, `GO-2026-6610`, `GO-2026-6611`, `GO-2026-6612`, `GO-2026-6617`, `GO-2026-6860`, `GO-2026-6866`, `GO-2026-7051`, `GO-2026-7052`. The captured metadata reports fixes across 0.60.0, 0.62.0 and 0.64.0; some related findings map to Go standard-library HTTP behavior.
  - OSV output includes aliases and repeated module/package records. Counts of raw identifiers or records must not be presented as a deduplicated vulnerability count.
- **Go reachability evidence:** `go mod why -m` showed transitive dependency paths through the pinned Stellar SDK and its cloud/storage or test dependencies. This establishes why the modules occur in the module graph, not that the affected packages are compiled into this application.
- **Application package-closure checks:** on the operator's local checkout, `go list ./...` succeeded and listed 14 application packages. The exact affected import-prefix grep over `go list -deps -test ./...` found no matches. Cross-platform checks for `GOOS=linux` and `GOOS=windows`, both `GOARCH=amd64` and `CGO_ENABLED=0`, each completed with exit code **0** and found no packages under the six affected module prefixes (AWS SDK v1, go-jose/v4, OpenTelemetry, x/crypto and x/net). The operator's Go version during these package-closure checks was **1.25.1**, not the repository CI pin **1.25.13**; repeat with 1.25.13 before treating this as final pinned-toolchain evidence. These checks do not cover every architecture, build-tag combination, or dependency-internal test configuration.
- **Go govulncheck context:** the earlier `govulncheck -show verbose ./...` run under Go 1.25.13 reported zero vulnerabilities in called imported packages, 20 vulnerabilities in required modules for which it did not find calling code, and the separate Windows-specific standard-library finding `GO-2026-6604`. Its exit code was **3**. This does not establish that the full Go module graph is vulnerability-free.
- **Triage conclusion:** npm and Rust lockfiles have zero findings in the recorded scans. The Go module graph contains advisory records, but the affected import paths were not observed in the tested Linux/Windows application package closures. Classify these as **module-graph advisories with no affected application packages observed in the tested closures**, not as universally false positives or resolved vulnerabilities. Do not bulk-upgrade transitive dependencies solely to make the OSV module inventory empty. Preserve the existing Stellar SDK and XDR pins unless a specific, reachable defect justifies a reviewed change.
- **Verification boundary:** all scan and package-closure results above are operator-reported local evidence. No source, dependency, CI, GitHub security setting, or workflow file was changed by this scan. No new test or post-merge CI success is claimed.
- **Exact next task:** ~~repeat `go list -deps -test` reachability checks and `govulncheck` with Go **1.25.13**~~ — completed below.
- **Unresolved:** `GO-2026-6604`; Go module-graph advisory applicability outside the tested package closures; independent security audit; independent review enforcement; final release-readiness review/freeze.


---

## Go 1.25.13 Dependency Scan and Reachability Verification — 2026-12-22

- **Scan baseline:** `main` at `3ff3650` (PR #32 merged). Scan date: `2026-12-22T08:31:40Z`.
- **Go version:** `go1.25.13 linux/amd64` (CI-pinned toolchain, locally installed via `golang.org/dl`).
- **govulncheck:** `v1.11.0`, vulnerability database updated `2026-12-16T21:59:06Z`.

### govulncheck results (Go 1.25.13 standard library)

Command: `govulncheck -show verbose ./...` with `GOROOT` set to Go 1.25.13.

- **Symbol-level findings (code is affected):** `1` — **GO-2026-6604** (`os.Root.Mkdir` can follow junctions out of root on Windows; fixed in `go1.26.9`, no fix in `go1.25.x`; platform: `windows` only).
  - Affected call sites: `evidence.WriteBundle` → `os.Root.Mkdir`, `os.Root.RemoveAll`, `os.Root.OpenRoot`, `os.Root.Lstat`; `evidence.WriteComparisonReportV2` → `os.Root.Remove`.
  - **Disposition:** Windows-specific. CI runs Ubuntu 24.04. The project documents `ProcessRunner` isolation limits in `SECURITY.md` and does not claim Windows platform support in CI. This advisory is not fixable within the `go1.25.x` release series. Accepted as a documented, platform-specific residual risk.
- **Package-level findings:** `0`.
- **Module-level findings (code does not appear to call):** `19` standard-library advisories, all fixed in `go1.26.x` only (not backported to `go1.25.x`). These affect `net/http`, `net/http/httputil`, `mime/multipart`, `net/textproto`, `crypto/tls`, `crypto/x509`, `html/template`, and `net/url` modules. None were found in called code paths.
- **Exit code:** `3` (findings reported).

### Application package-closure checks (Go 1.25.13)

Previously recorded checks used Go 1.25.1. These repeat the analysis with the CI-pinned Go 1.25.13.

| Configuration | Advisory-affected packages in closure |
|---|---|
| `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go1.25.13 list -deps ./...` | **0** |
| `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go1.25.13 list -deps ./...` | **0** |
| `go1.25.13 list -deps -test ./...` | **0** |

Checked prefixes: `aws-sdk-go`, `go-jose`, `opentelemetry`, `x/crypto`, `x/net`. Zero matches across all configurations, consistent with the Go 1.25.1 results recorded earlier. The previously recorded 20 module-graph advisories are confirmed as **module-graph advisories with no affected application packages observed in the tested closures** under Go 1.25.13.

### OSV-Scanner results (2026-12-22)

- **OSV-Scanner:** `v2.7.1` (`osv-scalibr 0.5.3`).
- **Packages scanned:** 174 total (41 npm, 36 Cargo, 97 Go module graph).
- **npm:** `0` findings.
- **Cargo:** `0` findings.
- **Go:** `26` unique advisory IDs across Go module-graph packages.
- **Exit code:** `1` (findings reported; not a scanner execution failure).

### npm audit and cargo audit (2026-12-22)

- **npm audit** (`adapters/js-xdr-adapter/`): `0` vulnerabilities (info: 0, low: 0, moderate: 0, high: 0, critical: 0).
- **cargo audit** (`adapters/rust-xdr-adapter/`, cargo-audit with 1673 advisories): `0` vulnerabilities across 36 locked crates.

### Full local verification (2026-12-22)

All commands run against `main` at `3ff3650`:

- `gofmt -l .`: clean (0 unformatted files).
- `go mod verify`: all modules verified.
- `go vet ./...`: passed.
- `go build ./...`: passed.
- `go test ./... -count=1`: 13/13 Go test packages passed.
- `go test -race ./... -count=1`: 13/13 Go test packages passed (`cmd/workbench-worker` 163.677s).
- `(cd adapters/js-xdr-adapter && npm ci && npm run check && npm test)`: 11/11 passed.
- `(cd adapters/rust-xdr-adapter && cargo fmt --check && cargo check --locked && cargo test --locked && cargo build --release --locked)`: 9/9 passed, release build succeeded.
- `git diff --check`: clean.
- `mdbook build` (`v0.5.4`): exit 0, zero warnings.
- `workbench-worker help` / `version`: exit 0, correct output.
- `go-ingest-adapter help` / `version`: exit 0, correct output.
- Secrets scan (tracked files): 0 real secrets found (only test-pattern strings in `reportsafety` test files).

### Security scan summary

| Ecosystem | Scanner | Version | Findings | Reachable |
|---|---|---|---|---|
| Go (std lib) | govulncheck | v1.11.0 | 1 symbol (GO-2026-6604, Windows-only) + 19 module-level | 1 (Windows platform only) |
| Go (modules) | govulncheck + go list | Go 1.25.13 | 0 in application package closure | 0 |
| Go (modules) | OSV-Scanner | 2.7.1 | 26 unique advisory IDs | 0 (not in application closure) |
| npm | npm audit | npm 11.19.0 | 0 | 0 |
| npm | OSV-Scanner | 2.7.1 | 0 | 0 |
| Cargo | cargo audit | 0.22.2 | 0 | 0 |
| Cargo | OSV-Scanner | 2.7.1 | 0 | 0 |
| Secrets | grep patterns | — | 0 real secrets | — |

### Disposition

- **GO-2026-6604:** Accepted as documented Windows-specific residual risk. Not fixable in `go1.25.x`. CI uses Ubuntu 24.04; Windows is not a CI-tested platform.
- **Go module-graph advisories:** Classified as module-graph advisories with no affected application packages observed in the tested closures under Go 1.25.13 across Linux/amd64, Windows/amd64, and test configurations. Stellar SDK and XDR pins preserved.
- **npm and Cargo:** Clean — zero findings across all scanners.
- **No independent security audit** has been performed. This scan does not constitute one.
- **Unresolved:** independent security audit; independent review enforcement; final release-readiness review/freeze.
