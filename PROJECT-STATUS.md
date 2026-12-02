# Project Status: Stellar Integrity Workbench

**Repository:** `LedgerWorkbench/stellar-integrity-workbench`
**Active Feature Branch:** `feat/js-adapter-conformance`
**Main Baseline:** `0bb24baf9954e4c96a8b04b13187a791e699063d` (unchanged)
**Phase 6 Baseline (`feat/core-engine-foundation`):** `620d8f3c0a627f693060d97a523cc27575ef5c6a` (unchanged)

## 1. Completed Phases and Implementation Units

### Phase 6: Core Engine Foundation (`feat/core-engine-foundation`, accepted at `620d8f3`)
- **Units 1–2:** Corpus manifest JSON Schema (`1.0.0`), `internal/corpus` validation, and `internal/domain` types.
- **Unit 3:** Root-confined local file source (`internal/source/localfile`) using Go 1.25 `os.Root`, non-blocking regular-file checks, bounded reads, and SHA-256 verification.
- **Unit 4:** Adapter Process Protocol v1 (`internal/adapter`, `schemas/adapter-request.schema.json`, `schemas/adapter-result.schema.json`) and bounded `ProcessRunner`.
- **Unit 5:** Go ingestion adapter (`cmd/go-ingest-adapter`, `internal/adapter/goingest`) pinned to `github.com/stellar/go-stellar-sdk v0.9.0`, plus `tools/extract-ledger-meta`.
- **Unit 6:** Typed assertion engine (`internal/assertion`) with bounded transaction hash truncation handling.
- **Unit 7:** Immutable evidence bundle writer and read-only verifier (`internal/evidence`, `schemas/evidence-bundle.schema.json`).
- **Unit 8:** Deterministic JSON/Markdown reporting (`internal/reporting`) and pre-persistence sensitive-content validation (`internal/reportsafety`).
- **Unit 9:** End-to-end worker CLI (`cmd/workbench-worker`) with failed-run evidence preservation, pre-parse manifest safety validation, and sanitized error logging.
- **Unit 10:** GitHub Actions CI (`.github/workflows/core-ci.yml`) and architecture/security/contributing documentation.

### Phase 7: Independent SDK Integration & Cross-SDK Conformance (`feat/js-adapter-conformance`)
- **Unit 0 (`5b7a18b`):** ADR-001 ([`docs/architecture/adr-001-js-adapter-integration.md`](docs/architecture/adr-001-js-adapter-integration.md)) and `.gitignore` update (`node_modules/`).
- **Unit 1 (`7fb12fd`):** Shared `LedgerSemanticProjection` v1 contract, strict parser, validator, and canonical SHA-256 hasher (`internal/adapter/projection.go`).
- **Units 2–3 (`a196cab`, `58914cf`):** Independent JavaScript XDR adapter (`adapters/js-xdr-adapter`) on Node.js `24.21.0` pinned to `@stellar/stellar-sdk@17.4.0`, decoding `LedgerCloseMeta` V0/V1/V2 (`xdr.LedgerCloseMeta.fromXdr`) into `LedgerSemanticProjection` v1.
- **Unit 4 (`6c667a4`):** Allowlisted `js-xdr` registration in `internal/adapter.NewProductionRegistry`, `Lookup`, and fixed-argument `ProcessRunner` execution.
- **Unit 6 (`fe82f97`):** Adapter-neutral `SupportedAssertionKinds` in `internal/evidence`, `schemas/comparison-report.schema.json` (`1.0.0`), and `internal/evidence/compare.go` (`CompareProjections`, `WriteComparisonReport`, `VerifyComparisonReport`).
- **Units 5 & 7 (`85fb547`):** `workbench-worker run --adapter go-ingest|js-xdr` and `workbench-worker compare` subcommand, plus parity, discrepancy, partial-failure, and `NODE_OPTIONS`-isolation tests.
- **Unit 8 (`2047cc3`, `de078fb`, `1b513c3`):** CI integration for Node.js `24.21.0` + `npm ci` + `npm run check` + `npm test`, Phase 7 architecture/security/contributing docs, and authentic Pubnet ledger `65695102` cross-SDK verification.

## 2. Relevant Phase 7 Commit SHAs

| Commit | Summary |
|---|---|
| `5b7a18b` | `docs(phase7): record JavaScript adapter integration decisions` |
| `7fb12fd` | `refactor(adapter): extract shared semantic projection contract` |
| `a196cab` | `feat(js-adapter): implement protocol v1` |
| `58914cf` | `feat(js-adapter): decode LedgerCloseMeta with Stellar SDK` |
| `6c667a4` | `feat(adapter): support trusted fixed-argument process launches` |
| `fe82f97` | `feat(evidence): support adapter-neutral evidence verification` |
| `85fb547` | `feat(worker): add multi-adapter replay comparison` |
| `2047cc3` | `ci: verify JavaScript adapter and cross-SDK conformance` |
| `de078fb` | `docs: document JavaScript adapter and cross-SDK comparison` |
| `1b513c3` | `docs: fix JS SDK API casing and record authentic sample parity` |

## 3. Verification Results

- **Clean-clone local verification (from `origin/feat/js-adapter-conformance` at `de078fb`):**
  - `cd adapters/js-xdr-adapter && npm ci && npm run check && npm test`: `5/5` passed (`0` failed, `0` skipped).
  - `gofmt -l .`: clean.
  - `go mod verify`: `all modules verified`.
  - `go vet ./...`: passed.
  - `go build ./...`: passed.
  - `go test ./... -count=1`: all 12 tested Go packages passed (`schemas` has no test files).
  - `go test -race ./... -count=1`: all 12 tested Go packages passed.
- **GitHub Actions CI (`Core Engine CI` on `feat/js-adapter-conformance`):**
  - Runs for `2047cc3` and `de078fb` passed (`✓`).

## 4. Authentic Sample Verification Status (Pubnet Ledger 65695102)

- **Status:** **VERIFIED (`match`, exit code `0`, `0` discrepancies)**
- **Retrieval & Extraction:** Downloaded `FC159281--65695102.xdr.zst` from AWS Public Blockchain S3, decompressed with `zstd`, and extracted `lcm_65695102.xdr` via `go run ./tools/extract-ledger-meta`.
- **Input Integrity:** `1,653,776` bytes; SHA-256 `0316872e732b0e341f69f92af0c589a1432309b6c4ef19860ee16423f738e9a3` (exact match).
- **Cross-SDK Comparison (`workbench-worker compare`, `cmp_650f342b884bbfedad4fbb27e0f4c82a`):**
  - `go-ingest` (`run_96d9ec83e4f1797e2fd491b288cdebf7`): `completed`, outcome `pass`, canonical projection SHA-256 `6bda26f190b207f033a7023de7b79c9b36f4a0e8d21dd6c9ce93c85b33b5cc5c`.
  - `js-xdr` (`run_48a4d4dd3a063e7fa920d290b81ede19`): `completed`, outcome `pass`, canonical projection SHA-256 `6bda26f190b207f033a7023de7b79c9b36f4a0e8d21dd6c9ce93c85b33b5cc5c`.
  - `233` exact field comparisons (`12` projection/ledger/transaction summary fields + `221` ordered transaction hashes, `hashes_truncated: false`), `0` discrepancies.
  - Horizon recorded values (`sequence: 65695102`, `protocol_version: 30`, `close_time_unix: 1795761582`, `ledger_hash`, `previous_ledger_hash`, `successful: 197`, `failed: 24`, `total: 221`) match both adapters identically.
  - Both independent run bundles and comparison report files (`0400` read-only) verified cleanly.

## 5. Remaining Limitations

- Local-only execution; remote manifest/input fetching, remote object storage, and digital signatures are not implemented.
- Cross-SDK comparison covers `LedgerSemanticProjection` v1 fields only; non-projected raw XDR fields (e.g., individual operation bodies and ledger entry changes) are outside v1 scope.
- `ProcessRunner` provides bounded subprocess isolation, not full OS container, memory cgroup, or network-namespace isolation.
- Pattern-based sensitive-content detection in `internal/reportsafety` is defense in depth, not exhaustive secret detection.
- Rust (`stellar-xdr`) adapter is not yet implemented.
- No independent security audit has been performed.

## 6. Exact Next Implementation Task (Phase 8)

**Phase 8 — Independent Rust XDR Adapter (`rust-xdr`) & Three-Way Cross-SDK Conformance:**
1. Integrate an independent Rust adapter (`adapters/rust-xdr-adapter`) pinned to an exact `stellar-xdr` crate version implementing Adapter Process Protocol v1 and `LedgerSemanticProjection` v1.
2. Register `rust-xdr` in `internal/adapter.NewProductionRegistry`, extend `evidence.CompareProjections` / `schemas/comparison-report.schema.json` (or comparison runner) to support multi-way (`go-ingest`, `js-xdr`, `rust-xdr`) comparison, and verify three-way parity on synthetic V0/V1/V2 fixtures and authentic Pubnet ledger `65695102`.
