# Project Status: Stellar Integrity Workbench

**Repository:** `LedgerWorkbench/stellar-integrity-workbench`
**Main HEAD:** `39cb8a36f45d53ee0ee7140e479a688a4ed7c0b2` (Phase 8 completed and merged)
**Active Documentation Branch:** `docs/adr-003-historical-operation-conformance`

## 1. Completed Phases

- **Phase 6 — Core Engine Foundation:** Corpus manifest schema (`1.0.0`), root-confined `localfile.Store`, Adapter Process Protocol v1, `go-ingest-adapter` (`github.com/stellar/go-stellar-sdk v0.9.0`), typed assertion engine, immutable `O_EXCL` `0400` evidence bundles, JSON/Markdown reporting, pre-persistence `reportsafety`, `workbench-worker` CLI, and GitHub Actions CI.
- **Phase 7 — Independent JavaScript SDK Integration:** ADR-001, shared `LedgerSemanticProjection` v1 contract and canonical SHA-256 hashing, `adapters/js-xdr-adapter` (`@stellar/stellar-sdk@17.4.0` on Node.js `24.21.0`), `ProcessRunner` fixed-arg execution, `comparison-report.schema.json` (`1.0.0`), `workbench-worker compare`, and authentic Pubnet ledger `65695102` two-way verification.
- **Phase 8 — Independent Rust XDR Adapter & Multi-Way Conformance (Merged to `main` at `39cb8a36`):** ADR-002, `adapters/rust-xdr-adapter` (`stellar-xdr = "=30.0.0"`, `rustc 1.97.1`), trusted `rust-xdr` registration, `schemas/comparison-report-v2.schema.json` (`2.0.0`), adapter-neutral `CompareProjectionsMulti`, `workbench-worker compare` 3-way default + `--adapters`, CI integration (`dtolnay/rust-toolchain`), and authentic Pubnet ledger `65695102` three-way parity (`cmp_28486388ead51cf5422aa0d364a0e9a7`, 233/233 fields match, canonical projection SHA-256 `6bda26f190b207f033a7023de7b79c9b36f4a0e8d21dd6c9ce93c85b33b5cc5c`).

## 2. Post-Merge CI Verification (`main`)

- **Workflow:** `Core Engine CI` on `main` (`push` at `39cb8a36f45d53ee0ee7140e479a688a4ed7c0b2`)
- **Result:** `✓` (passed in `2m50s`)

## 3. Phase 9 Architecture Proposal (ADR-003) — Not Yet Started

- **Document:** [`docs/architecture/adr-003-historical-protocol-regression-and-operation-level-conformance.md`](docs/architecture/adr-003-historical-protocol-regression-and-operation-level-conformance.md)
- **Status:** `Proposed` (awaiting independent architectural review; Phase 9 implementation has not started)
- **PR #2:** `OPEN` (`https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/2`, base `main`, head `docs/adr-003-historical-operation-conformance`)
- **Commit History on PR #2:**
  - `15bde58` — Initial ADR-003 proposal
  - `7e0de63` — Narrowed scope and strict limits
  - `f1788e9` — `PROJECT-STATUS.md` update
  - `df30c5a` — Corrective ADR-003 revision (five review findings addressed)
  - `edb0e77` — `PROJECT-STATUS.md` update
  - `7a5a79e` — Final focused ADR-003 corrective pass (fee-bump `has_inner_result`, deterministic 3-step error classification, concrete `MaxOperationProjectionBytes = 131072` / `128 KiB` ceiling)
- **Three Final Corrections Applied in `7a5a79e`:**
  1. Replaced `is_fee_bump` with `has_inner_result` (`true` iff `InnerResultPair` is present) so outer pre-execution failures (`void` arm) never falsely assert a non-fee-bump envelope.
  2. Specified a deterministic 3-step cross-SDK error classification procedure (`sdk_decode_failure` > `unknown_discriminant` > `out_of_projection_scope`) limiting raw wire inspection to the top-level 4-byte discriminant with conservative fallback on inner decode failures.
  3. Resolved `MaxOperationProjectionBytes = 131072` (`128 KiB`) alongside `MaxProjectedOperationTxs = 256` from the repository's actual `MaxManifestBytes` (`1 MiB`) artifact and comparison-report bounds.
- **Validation Commands & Outcomes:**
  - `git diff --staged --check` on `7a5a79e`: passed (`0` errors).
  - Structural & path validation on ADR-003 (`213` lines): passed (all 7 code/doc paths verified present).

## 4. Remaining Uncertainties / Open Questions

- Which exact historical Pubnet ledger sequences (verified via direct XDR inspection and archive cross-checks) will be selected in Phase 9 Unit 1 for Protocols 13, 18/19, 20, and 23?

## 5. Remaining Limitations

- Local-only execution; remote manifest/input fetching, remote object storage, and digital signatures are not implemented.
- Cross-SDK comparison currently covers `LedgerSemanticProjection` v1 fields only; operation-level conformance is proposed in ADR-003 but not yet implemented.
- `ProcessRunner` provides bounded subprocess isolation, not full OS container, memory cgroup, or network-namespace isolation.
- Pattern-based sensitive-content detection in `internal/reportsafety` is defense in depth, not exhaustive secret detection.
- No independent security audit has been performed.

## 6. Exact Next Task

Independent architectural review of revised **ADR-003** (PR #2). Do not merge PR #2 or begin Phase 9 implementation until ADR-003 is explicitly accepted.
