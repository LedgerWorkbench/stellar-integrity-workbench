# Project Status: Stellar Integrity Workbench

**Repository:** `LedgerWorkbench/stellar-integrity-workbench`
**Main baseline:** `39cb8a36f45d53ee0ee7140e479a688a4ed7c0b2` (Phase 8 merged)
**Phase 9 implementation branch:** `feat/phase9-operation-conformance`
**Phase 9 implementation head:** `19b7a6375abdd401e9722f593f940b28b3c1a787`
**ADR documentation branch:** `docs/adr-003-historical-operation-conformance`

## 1. Completed phases

- **Phase 6 — Core Engine Foundation:** Go core, corpus manifest, root-confined local storage, adapter protocol, evidence bundles, reporting, worker CLI, and CI.
- **Phase 7 — JavaScript SDK integration:** Independent JS XDR adapter, shared projection v1, comparison workflow, and authentic Pubnet ledger 65695102 two-way verification.
- **Phase 8 — Rust adapter and multi-way conformance:** Independent Rust XDR adapter, three-adapter registry, comparison report v2, multi-way comparison, and authentic Pubnet ledger 65695102 three-way parity. Merged to `main` at `39cb8a36`.
- **Phase 9 — Operation-level conformance:** Units 0–8 are complete on `feat/phase9-operation-conformance`. The work adds bounded `ops-1` projections in Go, JavaScript, and Rust; canonical enum mappings; multi-way operation comparison; worker integration; historical fixture verification; acceptance tests; CI and documentation updates.

## 2. Phase 9 completion evidence

- **Unit 7:** Formal closure recorded in commits `9104f9617fec6e42ade73057f02fc9e291906c10` and `e16e70fae162d3a5654a5d9969a9a87242fcfb80`. Authentic Pubnet ledger 50496895 was verified as a complete-LCM TransactionMetaV3 fixture; three-adapter parity reported 259 field comparisons and zero discrepancies. Testnet fixtures verified operation types 25 and 26.
- **Unit 8 CI branch trigger:** `7151d62`.
- **Unit 8 documentation/status reconciliation:** `19b7a6375abdd401e9722f593f940b28b3c1a787`.
- **Clean-clone verification (reported for Unit 8):** JavaScript 11/11 tests; Rust 9/9 checks/tests; Go 13/13 packages, including race tests; formatting, vet, build, and module verification passed. Raw historical XDR fixtures are intentionally external to Git; the environment-dependent historical test skips when no fixture path is supplied.
- **GitHub Actions on Unit 8 head:** Core Engine CI push run [48664598556](https://github.com/LedgerWorkbench/stellar-integrity-workbench/actions/runs/48664598556) and pull-request run [48664611982](https://github.com/LedgerWorkbench/stellar-integrity-workbench/actions/runs/48664611982) both completed successfully.

These records establish completed implementation units and reported verification. They do not establish that Phase 9 has been merged into `main` or released.

## 3. Owner-approved scope qualifications and remaining limitations

- Authentic complete-`LedgerCloseMeta` TransactionMetaV0/V1 coverage is waived based on the historical Stellar Core emission boundary; synthetic V0/V1 tests remain.
- Per-transaction V0/V1 metadata testing is deferred to a possible future phase.
- Operation types 25 and 26 were verified using Testnet fixtures because BigQuery billing access was unavailable.
- Raw historical XDR captures remain external to Git; provenance, integrity, and verification records are documented in the validation inventory.
- SCP checkpoint-chain verification deviations are documented in the Unit 7 evidence record.
- `ProcessRunner` provides bounded subprocess execution, not an OS-level memory sandbox.
- Node.js 20 deprecation annotations in pinned GitHub Actions are non-failing maintenance items.
- The project-wide documentation audit remains deferred until implementation integration, as previously agreed.

## 4. Open pull requests and governance

- **PR #2 — ADR-003:** [Open](https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/2), documentation branch `docs/adr-003-historical-operation-conformance` → `main`. This PR contains the ADR and this status record.
- **PR #4 — Phase 9 implementation:** [Open](https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/4), branch `feat/phase9-operation-conformance` → `main`.
- Both PRs were verified open and unmerged on 2026-12-10. Neither is authorized to merge automatically. The repository owner retains each merge decision.

## 5. Exact next task

Complete owner governance review of the reconciled PR #2. If approved, merge PR #2 only with explicit owner authorization. Then reconcile PR #4 against the resulting `main`, rerun and verify its required CI, and present it for a separate merge decision. After implementation integration and owner authorization, perform the final project-wide documentation audit.
