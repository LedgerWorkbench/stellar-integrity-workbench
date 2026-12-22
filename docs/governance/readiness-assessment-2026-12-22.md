# Repository Readiness Assessment — 2026-12-22

> **Historical note:** This assessment incorporates the post-release state through PR #38. It preserves the original pre-release record and distinguishes historical test baselines from verification performed on the current `main` commit.

**Assessment baseline:** `main` at `5635e1476c52de2fd0d15f47ee428f53d04d1298` (PR #38 merged 2026-12-22; PRs #32–#38 integrated).
**Published release:** `v0.1.0` — tag `ed631bb` → `7731805` (PR #35 merge commit). GitHub Release: https://github.com/LedgerWorkbench/stellar-integrity-workbench/releases/tag/v0.1.0
**Assessor:** Repository owner session, 2026-12-22.
**Purpose:** Dated snapshot of repository readiness across engineering, security, documentation, governance, and release gates — updated post-release.

---

## 1. Engineering Verification

| Check | Result | Notes |
|---|---|---|
| `gofmt -l .` | CLEAN | 0 unformatted files |
| `go mod verify` | PASS | All modules verified |
| `go vet ./...` | PASS | Exit 0 |
| `go build ./...` | PASS | Exit 0 |
| `go test ./... -count=1` | PASS | 13/13 packages |
| `go test -race ./... -count=1` | PASS | 13/13 packages |
| JS `npm ci && npm run check && npm test` | PASS | 11/11 tests, 0 audit vulns |
| Rust `cargo fmt --check && cargo check --locked && cargo test --locked && cargo build --release --locked` | PASS | 9/9 tests |
| `git diff --check` | CLEAN | No whitespace errors |
| `mdbook build` (v0.5.4) | PASS | 0 warnings |
| `workbench-worker help` / `version` | PASS | `workbench-worker dev (sdk v0.9.0)` |
| `go-ingest-adapter help` | PASS | Exit 0 |
| CI on `main` (run `51017349395`) | SUCCESS | `7731805` (v0.1.0 tag target), Go 1.25.13 / Node.js 24.21.0 / Rust 1.97.1 |
| CI on `main` (run `51129737996`) | SUCCESS | `83e6e1a` (PR #36 merge), Go 1.25.13 / Node.js 24.21.0 / Rust 1.97.1 |
| CI on `main` (run `51131523996`) | SUCCESS | `92d7218` (PR #37 merge; historical pre-PR #38 baseline) |
| CI on `main` (run `51137710846`) | SUCCESS | `5635e14` (PR #38 merge); required Go Core Verification, including the authentic Testnet demo step, passed |
| Documentation CI on `main` (run `51137710924`) | SUCCESS | `5635e14` (PR #38 merge); mdBook build passed |
| `./demo.sh` (one-command Testnet demo) | PASS | Candidate commit `fa06aa6`, CI run #103: 158 field comparisons, 0 discrepancies, Testnet ledger 5818357; required demo step also passed on merged `main` in run #104 |

**Go toolchain:** Go 1.25.13 (CI-pinned), tested locally and in CI.

---

## 2. Security Scan Results

| Ecosystem | Scanner | Version | Findings | Reachable |
|---|---|---|---|---|
| Go (std lib) | govulncheck | v1.11.0 | 1 symbol: GO-2026-6604 (Windows-only) | Windows only; CI uses Ubuntu 24.04 |
| Go (modules) | govulncheck + `go list -deps` | Go 1.25.13 | 0 in app package closure | 0 |
| Go (modules) | OSV-Scanner | 2.7.1 | 26 unique advisory IDs | 0 (not in app closure) |
| npm | npm audit | npm 11.19.0 | 0 | 0 |
| npm | OSV-Scanner | 2.7.1 | 0 | 0 |
| Cargo | cargo audit | 0.22.2 | 0 | 0 |
| Cargo | OSV-Scanner | 2.7.1 | 0 | 0 |
| Secrets | Pattern scan | — | 0 real secrets | — |

**GO-2026-6604 disposition:** Windows-specific `os.Root.Mkdir` junction-traversal advisory. Fixed only in `go1.26.9`, not backported to `go1.25.x`. CI uses Ubuntu 24.04. Accepted as documented residual risk. See `PROJECT-STATUS.md` for full analysis.

**No independent security audit** has been performed.

---

## 3. Network Evidence Verification

### Testnet Transactions (verified against Horizon 2026-12-22)

| Hash | Expected Ledger | Expected Op Type | Horizon Status | Match |
|---|---|---|---|---|
| `5f20f76...0cd59` | 5818357 | `extend_footprint_ttl` (25) | 200 OK, ledger 5818357, type_i 25 | YES |
| `63d700d...18972` | 5818357 | `extend_footprint_ttl` (25) | 200 OK, ledger 5818357, type_i 25 | YES |
| `76813c1...22720` | 6059628 | `restore_footprint` (26) | 200 OK, ledger 6059628, type_i 26 | YES |

### Pubnet Ledger 50496895

- Horizon returns **410 Gone** (outside retention window).
- Provenance established via SCP-anchored trusted-checkpoint verification chain: 13 segments, 240,522 checkpoints from live SCP anchor to target ledger, with Captive Core replay and direct XDR inspection.
- Header hash `3bd69b0d3584f89f1fbc2b676ef7f771ac3e07f610f2206af23ea26bcca44682` verified through checkpoint chain.
- Documented in `docs/validation/historical-fixture-inventory.md`.

### Other Pubnet Fixtures

- Ledgers `20000000` (Protocol 10, `LedgerCloseMetaV0`), `25000000` (Protocol 11, `LedgerCloseMetaV0`): historical fixtures with provenance documented in fixture inventory.
- All fixtures pass three-adapter `ops-1` parity verification.

---

## 4. Documentation Status

| Document | Status |
|---|---|
| `README.md` | Current — includes Quick Demo section (PR #36) |
| `ARCHITECTURE.md` | Current |
| `SECURITY.md` | Current |
| `CONTRIBUTING.md` | Current, consistent with CI |
| `CHANGELOG.md` | `## 0.1.0 — 2026-12-22` released (PR #35) |
| `PROJECT-STATUS.md` | Historical development record; current baseline is this assessment |
| `docs/` (mdBook, 21 pages) | Builds clean, deployed at Pages site |
| ADR-001, ADR-002, ADR-003 | All `Accepted`, consistent with implementation |
| Historical snapshots | Labeled with dates and superseding notes (PR #32) |
| `demo.sh` | One-command Testnet demo; portable prerequisite checks and required-CI execution added in PR #38 |
| `corpus/manifests/testnet-5818357-ops1.json` | Schema-validated corpus manifest (PR #36) |

**mdBook Pages site:** https://ledgerworkbench.github.io/stellar-integrity-workbench/ — live, serving current content (verified 2026-12-22).

---

## 5. Repository Governance

| Gate | Status |
|---|---|
| Branch protection: `Protect main` (#29261518) | ACTIVE — requires PRs, requires `Go Core Verification` check, blocks force-push/deletion |
| Required approvals | 0 (sole-maintainer configuration) |
| `delete_branch_on_merge` | Enabled |
| License | Apache-2.0 (`LICENSE` file present) |
| `CODE_OF_CONDUCT.md` | Present (Contributor Covenant) |
| `.github/PULL_REQUEST_TEMPLATE.md` | Present |
| Repository topics | `conformance`, `go`, `nodejs`, `rust`, `stellar`, `xdr` |
| Repository description | Set |
| Wiki | Disabled (docs via mdBook) |
| Issues | Enabled |
| Releases | 1 — `v0.1.0` published 2026-12-22 (`ed631bb` → `7731805`) |
| Tags | 1 — `v0.1.0` (annotated, targeting PR #35 merge commit) |
| Stale branches (remote) | No stale branches identified at the post-PR #38 baseline; the PR #38 feature branch was deleted after merge |

---

## 6. Adapter & Protocol Conformance

| Adapter | SDK Pin | Modes | Status |
|---|---|---|---|
| `go-ingest` | `go-stellar-sdk v0.9.0` | `decode_ledger_meta` (v1), `decode_ledger_operations` (ops-1) | Complete |
| `js-xdr` | `@stellar/stellar-sdk@17.4.0` | `decode_ledger_meta` (v1), `decode_ledger_operations` (ops-1) | Complete |
| `rust-xdr` | `stellar-xdr = "=30.0.0"` | `decode_ledger_meta` (v1), `decode_ledger_operations` (ops-1) | Complete |

- Three-adapter parity verified across Pubnet and Testnet fixtures.
- `ComparisonReportV2` schema `2.0.0` with backward-compatible `1.0.0` report verification.
- `ops-1` resource limits: `MaxProjectedOperationTxs = 32`, `MaxProjectedOperationsTotal = 200`, `MaxOperationProjectionBytes = 24,576`.
- Worst-case 8-way report verified within `1 MiB` budget.

---

## 7. Known Limitations and Waivers

1. **TransactionMetaV0/V1 complete-LCM coverage:** Waived by owner (2026-12-09). These meta versions are unemitted by released Stellar Core versions. Covered by synthetic tests only.
2. **GO-2026-6604:** Windows-only stdlib advisory, not fixable in `go1.25.x`. Accepted.
3. **Go module-graph advisories:** 19 stdlib advisories (go1.26.x fixes only), 26 OSV advisory IDs. Zero affected application packages in tested closures.
4. **No independent security audit** has been performed.
5. **No independent review enforcement:** Sole-maintainer repository with 0 required approvals.
6. **Raw historical XDR captures:** Kept external to Git per policy.

---

## 8. Release Status

**Release `v0.1.0` has been published.**

- **Tag:** `v0.1.0` (annotated `ed631bb` → merge commit `7731805`)
- **GitHub Release:** https://github.com/LedgerWorkbench/stellar-integrity-workbench/releases/tag/v0.1.0
- **Created:** 2026-12-22T09:04:45Z
- **CHANGELOG:** `## 0.1.0 — 2026-12-22` section present and complete

| Prerequisite | Status |
|---|---|
| All tests passing (Go, JS, Rust) | YES |
| CI green on `main` | YES (run `51017349395` on `7731805`; run `51129737996` on `83e6e1a`) |
| Security scans recorded | YES (PR #33 merged) |
| Documentation current | YES (includes Quick Demo, PR #36) |
| Governance applied | YES |
| Release published | YES — `v0.1.0` |
| Known limitations documented | YES |
| Owner-approved waivers documented | YES |
| One-command demo | YES — `./demo.sh` verified (158 field comparisons, 0 discrepancies) |

---

## 9. Merged PRs (Post-Release)

| PR | Title | Merge SHA | Date |
|---|---|---|---|
| #32 | docs: reconcile stale baselines and label historical snapshots | `3ff3650` | 2026-12-22 |
| #33 | docs(security): record Go 1.25.13 govulncheck, OSV-Scanner, and full verification | `52ccc5b` | 2026-12-22 |
| #34 | docs(governance): add dated repository readiness assessment | `7ce53bb` | 2026-12-22 |
| #35 | docs: update readiness assessment and changelog for v0.1.0 release | `7731805` | 2026-12-22 |
| #36 | feat: add one-command Testnet cross-SDK demonstration | `83e6e1a` | 2026-12-22 |
| #37 | docs: post-release readiness reconciliation | `92d7218` | 2026-12-22 |
| #38 | fix(demo): make Testnet verification portable and enforce it in CI | `5635e14` | 2026-12-22 |

---

## 10. Remaining Owner Decisions

1. **Independent security audit** — not performed; owner decides if needed (deferred, not a release blocker).
2. **Independent review enforcement** — 0 required approvals is correct for sole-maintainer but noted as a governance gap for any future collaborators.
3. **Submission scope disclosure** — the project processes authentic Stellar Testnet data in a read-only local demo. It does not deploy a project contract or submit transactions. Describe this behavior directly in the submission; do not characterize the project as an on-chain deployment.

---

## 11. Clean-Clone Verification (2026-12-22)

### Pre-release verification (baseline `7ce53bb`)

Performed against `main` at `7ce53bb` in a fresh `git clone` with no prior build artifacts. All checks passed: 13/13 Go packages, 11/11 JS tests, 9/9 Rust tests, mdBook clean, CI runs `51013909528` and `51013909356` both succeeded.

### Post-release verification (tag `v0.1.0` → `7731805`)

Performed in `/tmp/clean_clone_verify_v010/repo` (fresh clone, no prior artifacts).
Toolchains: Go 1.25.1, Node.js v24.21.0, Rust 1.97.1, Cargo 1.97.1.

| Step | Result |
|---|---|
| `git clone` + checkout `v0.1.0` | PASS — HEAD = `7731805` |
| JS `npm ci && npm run check && npm test` | PASS — 11/11 tests, 0 audit vulns |
| Rust `cargo fmt --check && cargo check --locked && cargo test --locked && cargo build --release --locked` | PASS — 9/9 tests |
| `go mod verify` | PASS |
| `gofmt -l .` | PASS — 0 unformatted files |
| `go vet ./...` | PASS |
| `go build ./...` | PASS |
| `workbench-worker help` / `version` | PASS — `workbench-worker dev (sdk v0.9.0)` |
| `go-ingest-adapter help` | PASS |
| `go test ./... -count=1` | PASS — 13/13 packages |
| `go test -race ./... -count=1` | PASS — 13/13 packages |
| `mdbook build` | PASS — 0 warnings |
| Secrets/large binary check | PASS — 0 `.xdr`, `.env`, or `.key` files |
| Generated files check | PASS — no `node_modules/`, `target/`, or `book/` committed |

**All 19 verification steps passed.** No failures, no skips, no secrets, no generated files committed.

### Required-CI demo integration (PR #38)

- The authentic Testnet demo is included in the `Go Core Verification` job.
- `Go Core Verification` is the required status check configured by the active `Protect main` ruleset. A demo failure therefore blocks the normal PR merge path.
- The workflow installs `zstd` and uses the pinned Go, Node.js, and Rust toolchains. The script checks its runtime prerequisites and supports Linux `sha256sum` and macOS `shasum -a 256`.
- The test remains a network-backed read-only integration check. It downloads a pinned public Testnet archive and compares the data locally; it does not submit a transaction or deploy a contract.
- **PR #38 candidate verification:** Commit `fa06aa64ac8e43fdc64325ccc916ed436d2fe0ad` passed Core Engine CI run #103 (`51136230043`) on 2026-12-22. All applicable job steps completed successfully, including Go module/format/vet/build/tests, JavaScript checks, Rust format/check/test/build, Go race tests, zstd installation, and the authentic Testnet demo. The demo output was `match`, with `158` field comparisons and `0` discrepancies for Testnet ledger `5818357`. This is candidate-commit evidence, distinct from the post-merge `main` checks below.
- **Post-merge verification on current `main`:** Merge commit `5635e1476c52de2fd0d15f47ee428f53d04d1298` passed Core Engine CI run #104 (`51137710846`) on 2026-12-22. The required `Go Core Verification` job completed successfully, including the authentic Testnet demo step. Documentation (mdBook) workflow run #14 (`51137710924`) also completed successfully on the same commit.
- **Current baseline:** The assessment baseline for this dated record is PR #38 merge commit `5635e14`; PR #37 (`92d7218`) and candidate runs #102/#103 are retained only as historical evidence, not as current-main verification.

### Post-demo verification (one-command demo, `main` at `83e6e1a`)

| Step | Result |
|---|---|
| `./demo.sh` from development checkout | PASS — match, 158 field comparisons, 0 discrepancies |
| `go test ./... -count=1` after demo changes | PASS — 13/13 packages |
| Testnet tx hashes verified against Horizon | 3/3 return HTTP 200 |
| CI on `main` (run `51129737996`) | SUCCESS |
