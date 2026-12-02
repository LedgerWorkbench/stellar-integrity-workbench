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

## 3. Phase 9 Architecture Decision (ADR-003) — Accepted, Implementation Not Yet Started

- **Document:** [`docs/architecture/adr-003-historical-protocol-regression-and-operation-level-conformance.md`](docs/architecture/adr-003-historical-protocol-regression-and-operation-level-conformance.md)
- **Status:** `Accepted` (independently reviewed and architecturally accepted; progression to Phase 9 Unit 0 is authorized; Phase 9 implementation has not started)
- **PR #2:** `OPEN` (`https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/2`, base `main`, head `docs/adr-003-historical-operation-conformance` — documentation PR for the accepted ADR)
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
  - `42e6f3b` — `PROJECT-STATUS.md` update
  - `ea68f32` — ADR-003 Step 3 reachability alignment with pinned SDK definitions
  - `1ead0ad` — `PROJECT-STATUS.md` update
  - `037d295` — ADR-003 separation of Phase 8 defensive validators from normative Phase 9 classification
  - `988543d` — `PROJECT-STATUS.md` update
  - `603d6d9` — ADR-003 sequential Stage 1–4 classification procedure (replacing global precedence wording)
  - `519f681` — `PROJECT-STATUS.md` update
  - `4d55d29` — ADR-003 cross-SDK decoding-limit consistency (`limits.max_input_bytes`, depth `1500` alignment, documented SDK asymmetries)
  - `6870855` — `PROJECT-STATUS.md` update
  - `9b02662` — ADR-003 process-memory boundary correction (`Section 12.3` & `Section 14`)
  - `86b4b25` — `PROJECT-STATUS.md` update
  - `69114e8` (`69114e8211d0015ccff77caf4e4a3768f54f119c`) — `docs(adr): mark ADR-003 accepted and update project status`
- **Outstanding Phase 9 Implementation Obligations:**
  1. **Unit 1:** Retrieve and directly verify historical XDR fixtures, including targeted feature presence, three-SDK decoding, provenance, integrity, and licensing.
  2. **Unit 2:** Measure serialized projection and `ComparisonReportV2` sizes, including worst-case eight-adapter mismatch cases, and verify the `1 MiB` report limit.
- **Step 3 Reachability, Sequential Classification & Decoding Limits (`ea68f32`, `037d295`, `603d6d9`, `4d55d29`, `9b02662`):**
  1. **Pinned SDK & decoder inspection:** Inspected `internal/adapter/goingest/decoder.go` + `go-stellar-sdk@v0.9.0/xdr/xdr_generated.go`, `adapters/js-xdr-adapter/src/decoder.js` + `@stellar/stellar-sdk@17.4.0/lib/esm/xdr/generated/*.js`, and `adapters/rust-xdr-adapter/src/decoder.rs` + `stellar-xdr-30.0.0/src/generated/*.rs` across `GeneralizedTransactionSet`, `TransactionPhase`, `TxSetComponent`, `TransactionEnvelope`, `OperationBody`, `TransactionResultResult`, and `TransactionMeta`.
  2. **Step 3 reachability conclusion:** All three pinned SDKs represent the exact same variant sets for all seven inspected unions/enums, all three reject unknown inner discriminants during Step 2 decoding (`invalid_input`), and all represented variants are within `ops-1` scope. Therefore, **no reachable shared `out_of_projection_scope` case exists under the current pinned SDKs**.
  3. **Phase 8 defensive validators vs normative Phase 9 sequential rule (`Section 12`, `17.1`, `17.2`):** Documented that existing Phase 8 `decode_ledger_meta` validators (`validateGeneralizedTxSet` in Go; `validateDecodedStructure` in JS) return `unsupported_type` on synthetic/inconsistent in-memory structs unreachable from valid wire XDR, whereas Rust's `count_generalized_tx_set` uses exhaustive non-nullable enums (`invalid_input` only). Left Phase 8 decoders untouched and defined an explicit **sequential Stage 1–4 procedure** (Stage 1 outer framing -> Stage 2 full SDK decoding -> Stage 3 structural validation -> Stage 4 projection-scope validation), where an earlier stage terminates classification immediately.
  4. **Cross-SDK decoding-limit & process-memory boundary (`Section 5`, `11`, `12.3`, `14`, `17`):** Separated protocol/request limits (`limits.max_input_bytes` enforced pre-decode -> `input_too_large`; `limits.max_output_bytes` bounding captured stdout; `limits.timeout_ms` bounding wall-clock execution), SDK decoding limits (Stage 2 `depth` and `len` -> `sdk_decode_failure` / `invalid_input`), and projection output ceilings (`MaxProjectedOperationTxs = 256`, provisional `MaxOperationProjectionBytes = 131072` / `128 KiB` -> `projection_limit_exceeded`). Aligned Phase 9 `rust-xdr` `decode_ledger_operations` depth to `1500` to match Go (`DecodeDefaultMaxDepth = 1500`) and JS (`DEFAULT_MAX_DEPTH = 1500`, without a `maxDepth` option on `fromXdr`), while keeping Phase 8 `decode_ledger_meta` (`depth: 500`) unchanged. Clarified in `Section 12.3` and `Section 14` that `ProcessRunner` and request limits do not establish an OS-level process-memory sandbox, Go's `xdr.SafeUnmarshal` does not pass an explicit `MaxMemoryBytes` budget, JS/Rust lack equivalent SDK-level memory controls, and hard memory ceilings require host/container OS resource controls.
- **Validation Commands & Outcomes:**
  - `git diff --staged --check` on `ea68f32`, `037d295`, `603d6d9`, `4d55d29`, `9b02662`, and `69114e8`: passed (`0` errors).
  - `git diff origin/main -- internal/adapter/goingest/decoder.go adapters/js-xdr-adapter/src/decoder.js adapters/rust-xdr-adapter/src/decoder.rs`: empty (Phase 8 decoders unmodified).
  - Current-head CI (`69114e8211d0015ccff77caf4e4a3768f54f119c`): `Core Engine CI` run [`46988411543`](https://github.com/LedgerWorkbench/stellar-integrity-workbench/actions/runs/46988411543) (`completed`, `success`).
  - Previous-head CI (`86b4b257161910db500787d2d750dd37ca8eca28`): `Core Engine CI` run `46986881044` (`completed`, `success`).
  - `main` CI (`39cb8a36f45d53ee0ee7140e479a688a4ed7c0b2`): passed in `2m50s`.

## 4. Remaining Uncertainties / Open Questions

1. Does `MaxOperationProjectionBytes = 131072` (`128 KiB`) keep worst-case 3-way and 8-way `ComparisonReportV2` outputs (including `field_comparisons` and `discrepancies`) within `MaxManifestBytes` (`1 MiB`), or must Phase 9 Unit 2 lower the ceiling?
2. Which exact historical Pubnet ledger sequences (verified via direct XDR inspection and archive cross-checks) will be selected in Phase 9 Unit 1 for Protocols 13, 18/19, 20, and 23?

## 5. Remaining Limitations

- Local-only execution; remote manifest/input fetching, remote object storage, and digital signatures are not implemented.
- Cross-SDK comparison currently covers `LedgerSemanticProjection` v1 fields only; operation-level conformance is accepted in ADR-003 (`ops-1`) but not yet implemented.
- `ProcessRunner` provides bounded subprocess isolation, not full OS container, memory cgroup, or network-namespace isolation.
- Pattern-based sensitive-content detection in `internal/reportsafety` is defense in depth, not exhaustive secret detection.
- No independent security audit has been performed.

## 6. Exact Next Task

Phase 9 Unit 0: Record ADR-003 acceptance and establish the Phase 9 implementation branch from the verified main baseline.
