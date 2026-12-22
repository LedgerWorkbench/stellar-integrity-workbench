# Evidence Completion Review: Comparators, Dependencies and Public Claims

> **Superseded in part.** This review was conducted on 2026-12-11 at `main` baseline `3d41b0e` (PR #27). Its statement that "a full vulnerability scan of all Go, npm and Cargo resolved packages was not executed" was subsequently addressed: OSV-Scanner 2.7.1 scanned 174 packages (41 npm, 36 Cargo, 97 Go), npm audit reported 0 vulnerabilities, cargo audit 0.22.2 reported 0 vulnerabilities, and govulncheck found 0 vulnerabilities in called imported packages. Full scan evidence is recorded in `PROJECT-STATUS.md` Section "Full Dependency Scan and Reachability Reconciliation — 2026-12-11" and the PR #31 reconciliation. The comparator assessment and claim ledger sections below remain current.

- **Repository:** `LedgerWorkbench/stellar-integrity-workbench`
- **Review date:** 2026-12-11
- **Baseline:** `3d41b0e4b2f26be5c709d43fdc28a58faa8fad5d` (`main`, after PR #27)
- **Mode:** Bounded documentation/evidence review. No code, dependency versions, GitHub settings, issues, or deployment configuration changed.

## 1. Executive assessment

Two close public comparators materially overlap with this workbench: [XDRProof](https://github.com/XDRProof/xdrproof) and [ShapeCov](https://github.com/ABS-gmbh/shapecov). Both describe Stellar ledger corpora, multi-SDK conformance and indexer-oriented testing. Their published scope is broader in corpus coverage and/or real-indexer replay and static analysis. Stellar Integrity Workbench must not be described as the first, only, or uniquely comprehensive Stellar XDR conformance solution.

The defensible positioning is narrower: a local-first, offline-capable CLI/workbench for deterministic Go/JavaScript/Rust semantic-projection comparison, bounded allowlisted adapter execution, provenance-aware inputs, schema-validated reports and immutable local evidence bundles. This is a scope distinction, not an exclusive-capability claim.

Dependency review confirms pinned manifests/lockfiles and CI integrity/build checks. A targeted public-advisory spot-check was completed for selected npm transitive packages. A full vulnerability scan of all Go, npm and Cargo resolved packages was **not executed**. This review does not certify the dependency tree as vulnerability-free or replace an independent security audit.

## 2. Comparator assessment

### 2.1 Method and limits

Public project README/documentation and repository metadata were inspected on 2026-12-11. Metrics and results below are attributed to comparator documentation and were not independently rerun. Repository activity timestamps are snapshots.

### 2.2 Closest comparators

| Project | Published scope observed | Overlap | Difference and implication |
|---|---|---|---|
| [XDRProof](https://github.com/XDRProof/xdrproof) | Its README describes a shared corpus of rare valid Stellar ledgers, SDK conformance across JavaScript, Go, Rust and Python-related implementations, a real-indexer replay harness, and a Go linter. The README claims 264 entries / 635 variants and documents checks against Stellar Core and SDKs. | **Very high.** Shared ledger/XDR corpus, pinned SDK comparisons, historical regressions and reproducible test tooling overlap directly. | XDRProof describes a broader test kit: corpus breadth, independent expected-value/oracle work, indexer replay and linting. This workbench is smaller and focuses on local CLI execution, semantic projections, adapter process boundaries, report schemas and immutable evidence bundles. Treat it as a direct comparator. |
| [ShapeCov](https://github.com/ABS-gmbh/shapecov) | Its README describes a CAP-tagged real-ledger corpus, oracle-backed replay of unmodified indexers, a conformance runner for six SDK decoders plus Stellar Core, a Go linter and an indexer-hardening guide. Its README reports 117 corpus entries, 114 real ledgers and coverage/results that remain its own claims. | **Very high.** Cross-SDK decoding, protocol-shape coverage, historical fixtures and reproducible comparisons overlap directly. | ShapeCov additionally targets real indexer behavior, generated schema cases, linter rules and CAP coverage accounting. This workbench does not currently provide a real-indexer replay harness, static linter or broad schema-cell coverage report. |
| [Stellar Core](https://github.com/stellar/stellar-core) golden `LedgerCloseMeta` tests and `print-xdr` | Stellar Core documents capture/check modes for full LCM XDR golden files and a `print-xdr` command for decoding XDR. | **Partial / foundational.** It supplies a protocol implementation, decoder, golden data and a useful reference for valid emitted ledger metadata. | These facilities test and inspect Stellar Core's own output; they are not by themselves a three-SDK semantic comparison workbench with the evidence-bundle/report lifecycle implemented here. |
| [rs-stellar-xdr / stellar-xdr](https://github.com/stellar/rs-stellar-xdr) | Rust library and CLI for Stellar XDR types, encoding and decoding, including runtime-selected decoding and XDR-JSON features. | **Component-level.** It is the Rust decoder used here and independently decodes XDR. | A decoder/library/CLI is a building block, not the complete Go/JS/Rust adapter, projection and report workflow. |
| [Stellar Galexie](https://developers.stellar.org/docs/data/indexers/build-your-own/galexie) and [Go ingestion SDK](https://pkg.go.dev/github.com/stellar/go-stellar-sdk/ingest) | Galexie extracts, processes and exports ledger metadata to external storage; the Go SDK provides ingestion primitives and access to ledger metadata. | **Adjacent infrastructure.** These are data-source and ingestion building blocks. | Their primary purpose is extraction/ingestion and data pipelines, not independent multi-SDK conformance comparison and immutable local evidence reporting. |

### 2.3 Differentiation supported by this repository

1. Local-first, offline-capable CLI/workbench; no hosted service or paid infrastructure is required for ordinary test/replay workflows.
2. Fixed, allowlisted Go/JavaScript/Rust adapters run through a bounded subprocess protocol rather than loading arbitrary SDK code into the core process.
3. Canonical semantic projections (`v1` and opt-in `ops-1`), schema-validated comparison reports and immutable local evidence bundles.
4. Explicit byte-hash, source-provenance and evidence-classification controls that distinguish authentic historical fixtures from synthetic fixtures.
5. Deliberate non-goals: not a general-purpose indexer, SCP consensus replay engine, data lake, web service, or static-analysis linter.

These are distinctions of scope and implementation, **not proof that no comparator has similar features**. The strong claim “unique Stellar conformance tool” or “first cross-SDK XDR verifier” is unsafe in light of XDRProof and ShapeCov.

### 2.4 Capability matrix

| Capability | Stellar Integrity Workbench | XDRProof (published scope) | ShapeCov (published scope) |
|---|---|---|---|
| Local CLI / offline workflow | Core design | CLI test kit | Offline quickcheck; full checks have additional tool requirements |
| Go / JS / Rust semantic comparison | Yes, pinned three-adapter projections | Yes, broader SDK/build matrix | Yes, broader decoder matrix |
| Historical real-ledger fixtures | Yes; raw captures external to Git | Yes; larger published corpus | Yes; larger CAP-tagged published corpus |
| Immutable run bundles and schema-validated reports | Yes | Equivalent not established in reviewed README | Equivalent not established in reviewed README |
| Real indexer replay | No | Yes, described for wallet-backend and extensible adapters | Yes, described for wallet-backend, stellar-etl and Horizon |
| Static indexer linter | No | Yes | Yes |
| Broad XDR schema / union-arm coverage audit | No | Yes, coverage tooling described | Yes, CAP/schema coverage tooling described |
| SCP consensus replay / node replacement | No | Not its stated scope | Not its stated scope |

“Not established” means the reviewed source did not establish an equivalent capability; it is not proof the capability is absent from the full comparator repository.

### 2.5 Recommended positioning

Position Stellar Integrity Workbench as a focused **local-first cross-SDK semantic replay and evidence workbench**, complementary to broader corpus/indexer-audit systems. Do not copy their full corpus, replay, linter or coverage scope without a separate product decision and approved phase. The near-term value is trustworthy, reproducible evidence for a narrowly defined set of pinned adapters and projections.

## 3. Dependency inventory and security review

### 3.1 Inventory reviewed

| Ecosystem | Inventory files | Pinned/runtime baseline | Existing CI checks |
|---|---|---|---|
| Go | `go.mod`, `go.sum` | Go 1.25.0; direct requirements include `github.com/santhosh-tekuri/jsonschema/v6 v6.0.3` and `github.com/stellar/go-stellar-sdk v0.9.0`; transitive versions recorded in the module files. | `go mod verify`, `go vet ./...`, build, unit/integration and race tests. |
| npm | `adapters/js-xdr-adapter/package.json`, `package-lock.json` | Node 24.21.0; runtime dependency `@stellar/stellar-sdk 17.4.0`; lockfile v3 records resolved transitive packages and integrity hashes. | `npm ci`, syntax checks and adapter tests. |
| Cargo | `adapters/rust-xdr-adapter/Cargo.toml`, `Cargo.lock` | Rust 1.97.1; exact direct requirements: `hex 0.4.3`, `serde 1.0.229`, `serde_json 1.0.154`, `sha2 0.10.9`, `stellar-xdr 30.0.0`. | `cargo fmt --check`, `cargo check --locked`, `cargo test --locked`, `cargo build --release --locked`. |

Lockfiles and CI support reproducible dependency resolution and integrity checks. They do not establish that every resolved version has been checked against current vulnerability advisories.

### 3.2 CI and alert-state observation

The inspected `.github/workflows/core-ci.yml` includes dependency installation/lockfile enforcement, Go module verification, builds and tests. It does **not** include a dedicated vulnerability database scan such as `govulncheck`, `npm audit`, `cargo audit` or OSV-Scanner. These checks must not be described as vulnerability scanning.

The GitHub connector did not permit reading this repository's Dependabot alert or code-scanning alert endpoints. Their current state is **unknown**, not empty or clean. No Dependabot configuration was added, and no security settings were changed.

### 3.3 Targeted public-advisory spot-check

A limited spot-check was made against selected npm transitive dependencies and public advisories on 2026-12-11:

| Locked package | Locked version | Advisory and affected/fixed range | Result |
|---|---:|---|---|
| `follow-redirects` | `1.16.3` | [GHSA-mrwp-f3q8-3g9p](https://github.com/follow-redirects/follow-redirects/security/advisories/GHSA-mrwp-f3q8-3g9p): affected 1.16.0–1.16.1; fixed 1.16.2. | Locked 1.16.3 is above the stated fixed version. |
| `form-data` | `4.0.6` | [GHSA-hmw2-7cc7-3qxx](https://github.com/form-data/form-data/security/advisories/GHSA-hmw2-7cc7-3qxx): affected 4.0.0–4.0.5; fixed 4.0.6. | Locked 4.0.6 is the stated fixed version. |
| `google.golang.org/grpc` | `1.83.2` | [gRPC-Go security advisories](https://github.com/grpc/grpc-go/security/advisories): public advisory summaries identify fixes in the 1.83.x line through 1.83.2. | Version spot-check only; not a complete Go module scan. |

The locked `axios` version is `1.20.0`; upstream release notes document security hardening and relevant transitive dependency floors. This is context, not a substitute for scanning the complete npm lockfile.

### 3.4 Review result and remaining work

**Assessment: PARTIAL — inventory, integrity checks and selected advisory spot-check completed; comprehensive vulnerability review not completed.**

No vulnerability-free conclusion is made for the complete Go, npm or Cargo dependency graph. A few selected advisory checks cannot replace a package/version-aware scan of every resolved dependency. Outstanding work:

1. Run a complete version-aware scan of all three dependency graphs using current advisory data (for example OSV-Scanner, plus ecosystem-native tools where appropriate).
2. Retain machine-readable output, tool version, exact commit, scan timestamp, data-source timestamp where available, and command/exit status.
3. Triage findings by package path, reachable use, affected range, fixed version, severity and remediation decision.
4. Re-run after dependency changes and retain each new baseline.
5. Consider scheduled or PR scanning only through a separately approved CI change. No workflow change is part of this unit.

This review did not execute `govulncheck`, `npm audit`, `cargo audit` or OSV-Scanner against a local checkout.

### 3.5 Security boundaries preserved

The existing [`SECURITY.md`](../../SECURITY.md) remains accurate: no independent security audit has been performed; pattern-based secret scanning is defense in depth; and the subprocess runner does not provide OS container isolation, hard memory cgroups/`RLIMIT_AS`, network namespaces, or guaranteed grandchild process-tree reaping. Dependency review does not replace those controls.

## 4. Claim-to-evidence ledger

“Supported” means the inspected repository contains evidence for the claim within its stated scope; it does not imply independent certification.

| ID | Public claim / boundary | Primary repository evidence | Status | Qualification |
|---|---|---|---|---|
| C-01 | Local-first, offline-capable CLI/workbench. | `README.md`; `ARCHITECTURE.md`; `.github/workflows/core-ci.yml`; synthetic end-to-end test paths. | Supported, scoped. | Ordinary CI/test workflows do not require historical fixture downloads; retrieving external fixtures requires network access. |
| C-02 | Three independent Go, JavaScript and Rust adapters use pinned dependencies. | `go.mod`; JS `package.json` / lockfile; Rust `Cargo.toml` / lockfile; CI workflow. | Supported. | Pinned versions are part of the claim; SDK upgrades require revalidation. |
| C-03 | Adapters execute through a bounded, allowlisted subprocess protocol. | `ARCHITECTURE.md`; `SECURITY.md`; `internal/adapter`; adapter protocol docs and tests. | Supported, scoped. | Process separation/resource bounds are not a full OS sandbox or hard memory isolation. |
| C-04 | Compares canonical `v1` and opt-in `ops-1` semantic projections. | README; cross-SDK and ops-1 architecture docs; ADR-003; comparison schemas and tests. | Supported, scoped. | Only fields in versioned projections are compared; this is not equivalence of every original XDR field. |
| C-05 | Reports are schema-validated and deterministic. | `schemas/comparison-report-v2.schema.json`; `internal/evidence`; report generator/verifier tests. | Supported. | Applies to documented schema versions and supported projection contracts. |
| C-06 | Evidence bundles are immutable and independently re-verified. | `SECURITY.md`; `internal/evidence`; evidence-bundle docs and tests. | Supported, scoped. | Local filesystem controls are not remote tamper-proof storage or cryptographic signing. |
| C-07 | Inputs are provenance-aware and integrity-checked. | `docs/evidence-policy.md`; `docs/input-verification.md`; corpus schema; fixture inventory; extractor/inspector tools. | Supported, scoped. | Raw historical captures remain external to Git; derived serializations must not be represented as original compressed archive bytes. |
| C-08 | Authentic historical Pubnet and Testnet parity demonstrated. | Historical fixture inventory; Unit 7 scope decision; project status; ADR-003. | Supported for listed fixtures/adapters. | Preserve network, ledger, protocol, outer LCM and nested TransactionMeta distinctions. Do not imply all historical variants or protocol shapes are covered. |
| C-09 | Not a consensus replay engine, general indexer, hosted service or smart-contract product. | README scope boundary; architecture; ADR-003. | Supported as explicit non-goal. | Do not broaden claims beyond the implemented local CLI/workbench. |
| C-10 | Local untrusted-input security controls are implemented. | `SECURITY.md`; threat model; implementation/test references. | Supported, scoped. | No independent security audit, hard OS memory/network isolation, or exhaustive secret detection. |
| C-11 | Dependency versions pinned and integrity-checked in CI. | Go/npm/Cargo manifests and lockfiles; `.github/workflows/core-ci.yml`. | Supported. | Pinning/integrity is not vulnerability scanning; no full dependency scan was run. |
| C-12 | Unique, first, only, or most comprehensive Stellar conformance solution. | Comparator assessment, Section 2. | **Not supported; do not claim.** | XDRProof and ShapeCov are close material comparators with overlapping and broader published scope. |

## 5. Sources and review provenance

All repository paths refer to `main` at `3d41b0e4b2f26be5c709d43fdc28a58faa8fad5d` (2026-12-11). Key inventory blobs inspected:

- `go.mod`: `04839689aaa49fa9f8d15ac1cee78e044d018f89`
- JS `package.json`: `5e6be0afe6ca5f19543543efe66844a8f02f8085`
- JS `package-lock.json`: `8f54c74fd6a9ba243a3fc4b5adc489a75c5c3be5`
- Rust `Cargo.toml`: `ff6ea91a15206984ca1ba698e695be5edf24c5cd`
- Rust `Cargo.lock`: `b7395e7736b4a9eaedbe81fedeeeaa845230342b`
- CI workflow: `ea7be3dd56bb081afb6b4c67820a02e3eaaff08e`
- `SECURITY.md`: `5fcc82a347c44512225ed2dae7cc42604b0116c8`

External comparator and technical references:

- XDRProof: https://github.com/XDRProof/xdrproof and https://xdrproof.dev/docs
- ShapeCov: https://github.com/ABS-gmbh/shapecov
- Stellar Core golden LCM checks: https://github.com/stellar/stellar-core/blob/master/CONTRIBUTING.md
- Stellar Core `print-xdr`: https://github.com/stellar/stellar-core/blob/master/docs/software/commands.md
- Rust Stellar XDR: https://github.com/stellar/rs-stellar-xdr
- Galexie: https://developers.stellar.org/docs/data/indexers/build-your-own/galexie
- Go SDK ingest: https://pkg.go.dev/github.com/stellar/go-stellar-sdk/ingest
- OSV-Scanner: https://github.com/google/osv-scanner
- `follow-redirects` advisory: https://github.com/follow-redirects/follow-redirects/security/advisories/GHSA-mrwp-f3q8-3g9p
- `form-data` advisory: https://github.com/form-data/form-data/security/advisories/GHSA-hmw2-7cc7-3qxx
- gRPC-Go advisories: https://github.com/grpc/grpc-go/security/advisories

## 6. Conclusion and next actions

This package closes the **documentation and traceability** gaps by recording close comparators, documenting the dependency inventory and limited advisory checks, and mapping public claims to repository evidence. It does not close the full dependency-vulnerability scanning gap, provide independent security assurance, or establish release readiness.

**Next action:** owner review of this documentation package. Any full dependency scan, CI integration, dependency remediation, product-scope change or security-setting change must be separately authorized and preserve the existing architecture and no-Dependabot preference.
