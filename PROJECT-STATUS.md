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
  - `7a5a79e` — Final focused ADR-003 corrective pass (fee-bump `has_inner_result`, deterministic 3-step error classification, `MaxOperationProjectionBytes`)
  - `8cd4a89` — `PROJECT-STATUS.md` update
  - `151a054` — ADR-003 refinement (cross-SDK decoder error classification fallback & `128 KiB` `ComparisonReportV2` expansion analysis)
  - `02fb3bf` — `PROJECT-STATUS.md` update
  - `4cb0f9c` — ADR-003 inner-discriminant classification alignment & removal of unverified expansion estimate
- **Two Corrections Applied in `151a054` (Refined in `4cb0f9c`):**
  1. **Deterministic cross-SDK error classification (`Section 12` & `17.2`):** Verified `internal/adapter/goingest/decoder.go` (`go-stellar-sdk v0.9.0`), `adapters/js-xdr-adapter/src/decoder.js` (`@stellar/stellar-sdk@17.4.0`), and `adapters/rust-xdr-adapter/src/decoder.rs` (`stellar-xdr = "=30.0.0"`). Reconciled post-decode validator behavior (`validateGeneralizedTxSet`, `validateDecodedStructure`, exhaustive Rust enums): Step 2 SDK decode failures (including unknown inner discriminants rejected by the SDK) map conservatively to `sdk_decode_failure` (`invalid_input`), intentionally sacrificing distinguishing unknown inner discriminants rejected in Step 2 from malformed XDR; Step 3 valid-but-excluded variants (such as `validateGeneralizedTxSet` / `validateDecodedStructure` rejections) map to `out_of_projection_scope` (`unsupported_type`); Step 1 outer discriminants outside `{0, 1, 2}` and unmapped decoded structs map to `unknown_discriminant` (`unsupported_type`). Added explicit cross-SDK testability criteria for SDK decode failures versus post-decode validation failures in `Section 17.2`.
  2. **Projection budget & `ComparisonReportV2` expansion (`Section 11`, `17.1`, `17.2`, `18`):** Clarified `MaxOperationProjectionBytes = 131072` (`128 KiB`) is a proposed per-projection ceiling; removed unverified numerical expansion estimates (`10x–25x`) while preserving structural expansion analysis across `field_comparisons` and `discrepancies` (`json.MarshalIndent` across 3–8 adapters) vs `MaxManifestBytes` (`1 MiB`); made worst-case serialized-size measurement and enforcement mandatory in Phase 9 Unit 2.
- **Validation Commands & Outcomes:**
  - `git diff --staged --check` on `4cb0f9c`: passed (`0` errors).
  - ADR-003 structural & content validation (`221` lines): passed.

## 4. Remaining Uncertainties / Open Questions

1. Does `MaxOperationProjectionBytes = 131072` (`128 KiB`) keep worst-case 3-way and 8-way `ComparisonReportV2` outputs (including `field_comparisons` and `discrepancies`) within `MaxManifestBytes` (`1 MiB`), or must Phase 9 Unit 2 lower the ceiling?
2. Which exact historical Pubnet ledger sequences (verified via direct XDR inspection and archive cross-checks) will be selected in Phase 9 Unit 1 for Protocols 13, 18/19, 20, and 23?

## 5. Remaining Limitations

- Local-only execution; remote manifest/input fetching, remote object storage, and digital signatures are not implemented.
- Cross-SDK comparison currently covers `LedgerSemanticProjection` v1 fields only; operation-level conformance is proposed in ADR-003 but not yet implemented.
- `ProcessRunner` provides bounded subprocess isolation, not full OS container, memory cgroup, or network-namespace isolation.
- Pattern-based sensitive-content detection in `internal/reportsafety` is defense in depth, not exhaustive secret detection.
- No independent security audit has been performed.

## 6. Exact Next Task

Independent architectural review of revised **ADR-003** (PR #2). Do not merge PR #2 or begin Phase 9 implementation until ADR-003 is explicitly accepted.
