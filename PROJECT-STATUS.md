# Project Status: Stellar Integrity Workbench

**Repository:** `LedgerWorkbench/stellar-integrity-workbench`
**Main HEAD:** `39cb8a36f45d53ee0ee7140e479a688a4ed7c0b2` (Phase 8 merge commit)
**Active Documentation Branch:** `docs/adr-003-historical-operation-conformance`

## 1. Completed Phases

- **Phase 6 — Core Engine Foundation:** Corpus manifest schema (`1.0.0`), root-confined `localfile.Store`, Adapter Process Protocol v1, `go-ingest-adapter` (`github.com/stellar/go-stellar-sdk v0.9.0`), typed assertion engine, immutable `O_EXCL` `0400` evidence bundles, JSON/Markdown reporting, pre-persistence `reportsafety`, `workbench-worker` CLI, and GitHub Actions CI.
- **Phase 7 — Independent JavaScript SDK Integration:** ADR-001, shared `LedgerSemanticProjection` v1 contract and canonical SHA-256 hashing, `adapters/js-xdr-adapter` (`@stellar/stellar-sdk@17.4.0` on Node.js `24.21.0`), `ProcessRunner` fixed-arg execution, `comparison-report.schema.json` (`1.0.0`), `workbench-worker compare`, and authentic Pubnet ledger `65695102` two-way verification.
- **Phase 8 — Independent Rust XDR Adapter & Multi-Way Conformance (Merged to `main` at `39cb8a36`):** ADR-002, `adapters/rust-xdr-adapter` (`stellar-xdr = "=30.0.0"`, `rustc 1.97.1`), trusted `rust-xdr` registration, `schemas/comparison-report-v2.schema.json` (`2.0.0`), adapter-neutral `CompareProjectionsMulti`, `workbench-worker compare` 3-way default + `--adapters`, CI integration (`dtolnay/rust-toolchain`), and authentic Pubnet ledger `65695102` three-way parity (`cmp_28486388ead51cf5422aa0d364a0e9a7`, 233/233 fields match, canonical projection SHA-256 `6bda26f190b207f033a7023de7b79c9b36f4a0e8d21dd6c9ce93c85b33b5cc5c`).

## 2. Post-Merge CI Verification (`main`)

- **Workflow:** `Core Engine CI` on `main` (`push` at `39cb8a36f45d53ee0ee7140e479a688a4ed7c0b2`)
- **Result:** `✓` (passed in `2m50s`)

## 3. Phase 9 Architecture Proposal (ADR-003)

- **Document:** [`docs/architecture/adr-003-historical-protocol-regression-and-operation-level-conformance.md`](docs/architecture/adr-003-historical-protocol-regression-and-operation-level-conformance.md)
- **Status:** `Proposed` (Phase 9 implementation is not yet authorized)
- **PR #2:** `OPEN` (`https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/2`, base `main`, head `docs/adr-003-historical-operation-conformance`)
- **Initial ADR-003 Commit:** `15bde5897e3e1c7ff80ea92face090f8e245f86f`
- **Revised ADR-003 Commit:** `7e0de633fe0237d8ffa9d398f42de5aa7821b1f3`
- **Documentation Check Results:** `git diff --staged --check` passed (`0` errors); all 10 referenced repository paths in ADR-003 verified present on disk.

## 4. Outstanding Architectural Questions (ADR-003)

1. Exact `MaxOperationProjectionBytes` ceiling (`512 KiB` vs `1 MiB`) so `OperationSemanticProjection` and comparison reports remain comfortably within `MaxManifestBytes`.
2. Exact historical Pubnet ledger sequences to retrieve, extract, and verify across all three pinned SDKs in Phase 9 Unit 1 for Protocols 13, 18/19, and 20.

## 5. Remaining Limitations

- Local-only execution; remote manifest/input fetching, remote object storage, and digital signatures are not implemented.
- Cross-SDK comparison currently covers `LedgerSemanticProjection` v1 fields only; operation-level conformance is proposed in ADR-003 but not yet implemented.
- `ProcessRunner` provides bounded subprocess isolation, not full OS container, memory cgroup, or network-namespace isolation.
- Pattern-based sensitive-content detection in `internal/reportsafety` is defense in depth, not exhaustive secret detection.
- No independent security audit has been performed.

## 6. Exact Next Task

Independent architectural review of revised **ADR-003** (PR #2). Do not begin Phase 9 implementation until ADR-003 is accepted.
