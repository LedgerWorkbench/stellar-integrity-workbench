# Stellar Integrity Workbench

**Stellar Integrity Workbench** is a read-only, cross-SDK Stellar `LedgerCloseMeta` conformance and evidence-generation harness. It compares independent Go (`go-ingest`), JavaScript (`js-xdr`), and Rust (`rust-xdr`) adapters over identical immutable XDR inputs across both `v1` ledger-metadata projections (`decode_ledger_meta`) and `ops-1` operation-level projections (`decode_ledger_operations`), producing deterministic, schema-validated `ComparisonReportV2` evidence artifacts.

## What This Book Covers

This documentation book organizes the repository's canonical architecture specifications, Architecture Decision Records (ADRs), provenance and security policies, and historical validation records directly from `docs/`:

- **Architecture** — Core engine design, adapter process protocol (`v1`), adapter compatibility matrix, cross-SDK comparison engine, `ops-1` operation projection contract, replay lifecycle, assertion engine, evidence bundles, and reporting.
- **Architecture Decision Records** — Accepted ADRs governing the JavaScript adapter (`ADR-001`), Rust XDR adapter (`ADR-002`), and historical protocol regression & operation-level conformance (`ADR-003`).
- **Policies & Governance** — Evidence classification and provenance policy, immutable local input verification policy, and the Unit B2 governance audit.
- **Validation & Provenance** — Authentic Pubnet and Testnet ledger verification records, historical XDR fixture inventory, and the Phase 9 Unit 7 scope decision.

## Repository Root Documents

To avoid duplicating living operational documents, the following canonical files remain at the root of the [GitHub repository](https://github.com/LedgerWorkbench/stellar-integrity-workbench):

- [README.md](https://github.com/LedgerWorkbench/stellar-integrity-workbench/blob/main/README.md) — Project overview, quickstart, build/test commands, and verified capabilities.
- [ARCHITECTURE.md](https://github.com/LedgerWorkbench/stellar-integrity-workbench/blob/main/ARCHITECTURE.md) — High-level architectural overview and component map.
- [SECURITY.md](https://github.com/LedgerWorkbench/stellar-integrity-workbench/blob/main/SECURITY.md) — Security model, adapter isolation boundaries, and vulnerability reporting.
- [CONTRIBUTING.md](https://github.com/LedgerWorkbench/stellar-integrity-workbench/blob/main/CONTRIBUTING.md) — Contribution guidelines and verification checklist.
- [PROJECT-STATUS.md](https://github.com/LedgerWorkbench/stellar-integrity-workbench/blob/main/PROJECT-STATUS.md) — Detailed phase/unit delivery ledger and CI evidence.
- [CHANGELOG.md](https://github.com/LedgerWorkbench/stellar-integrity-workbench/blob/main/CHANGELOG.md) — Chronological summary of merged milestones.
- [LICENSE](https://github.com/LedgerWorkbench/stellar-integrity-workbench/blob/main/LICENSE) — Apache License 2.0.

## Scope & Documented Boundaries

- **Local, read-only verification:** The workbench operates on local immutable inputs with strict adapter allowlists, bounded subprocess execution, and strict JSON Schema validation (`ComparisonReportV2` capped at 1 MiB). It does not run a hosted service, web dashboard, or network submission pipeline.
- **Bounded `ops-1` resource limits:** Operation-level projections enforce a maximum of 32 `tx_processing` entries, 200 total `op_result_codes`, and 24,576 bytes of canonical JSON output.
- **Historical coverage boundaries:** Authentic historical parity has been verified across Pubnet Protocol `10`/`11` (`LedgerCloseMetaV0`), Pubnet Protocol `20` (`LedgerCloseMetaV1` with `TransactionMetaV3` on ledger `50496895`), Pubnet Protocol `30` (`LedgerCloseMetaV2` with `TransactionMetaV4`, including `v1` parity on ledger `65695102`), and Testnet Protocol `30` fixtures (`5818357` for Operation `25` and `6059628` for Operation `26`). Complete-`LedgerCloseMeta` `TransactionMetaV0` and `TransactionMetaV1` historical coverage is formally waived by owner decision (see [Phase 9 Unit 7 Scope Decision](validation/unit7-scope-decision.md)).
