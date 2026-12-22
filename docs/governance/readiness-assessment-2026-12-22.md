# Repository Readiness Assessment — 2026-12-22

**Baseline:** `main` at `7ce53bb` (PR #34 merged 2026-12-22; PRs #32, #33, #34 all integrated).
**Assessor:** Repository owner session, 2026-12-22.
**Purpose:** Dated snapshot of repository readiness across engineering, security, documentation, governance, and release gates.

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
| CI on `main` (run `51011517296`) | SUCCESS | `3ff3650`, Go 1.25.13 / Node.js 24.21.0 / Rust 1.97.1 |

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
| `README.md` | Current, matches CI and architecture |
| `ARCHITECTURE.md` | Current |
| `SECURITY.md` | Current |
| `CONTRIBUTING.md` | Current, consistent with CI |
| `CHANGELOG.md` | All entries under `## Unreleased` (no premature version) |
| `PROJECT-STATUS.md` | Baseline updated to `3ff3650` (PR #32) |
| `docs/` (mdBook, 21 pages) | Builds clean, deployed at Pages site |
| ADR-001, ADR-002, ADR-003 | All `Accepted`, consistent with implementation |
| Historical snapshots | Labeled with dates and superseding notes (PR #32) |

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
| Releases | 0 (no premature release) |
| Tags | 0 (no premature tag) |
| Stale branches (remote) | 0 — cleaned 2026-12-22 (`feat/core-engine-foundation`, `feat/js-adapter-conformance`, `feat/phase8-rust-xdr-conformance` deleted; all fully merged) |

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

## 8. Release Readiness

| Prerequisite | Status |
|---|---|
| All tests passing (Go, JS, Rust) | YES |
| CI green on `main` | YES (runs `51013909528`, `51013909356` on `7ce53bb`) |
| Security scans recorded | YES (PR #33 merged) |
| Documentation current | YES |
| Governance applied | YES |
| No premature version/tag/release | YES |
| Known limitations documented | YES |
| Owner-approved waivers documented | YES |

**Version proposal:** The CHANGELOG has all entries under `## Unreleased`. When the owner is ready to release, the recommended first version is `0.1.0` (pre-1.0, reflecting the project's current state as a working conformance tool without guaranteed API stability). The owner should decide the version number and release timing.

**No release has been created.** The owner must approve and create any release.

---

## 9. Open PRs Awaiting Owner Action

None. All PRs (#32, #33, #34) merged as of 2026-12-22.

---

## 10. Remaining Owner Decisions

1. **Independent security audit** — not performed; owner decides if needed (deferred, not a release blocker).
2. **Independent review enforcement** — 0 required approvals is correct for sole-maintainer but noted as a governance gap for any future collaborators.

---

## 11. Clean-Clone Verification (2026-12-22)

Performed against `main` at `7ce53bb` in a fresh `git clone` with no prior build artifacts.

| Step | Result |
|---|---|
| `git clone` + verify HEAD = `7ce53bb` | PASS |
| Working tree clean | YES |
| `npm ci` (js-xdr-adapter) | 0 vulnerabilities |
| `cargo build --locked` (rust-xdr-adapter) | Compiled |
| `go test ./... -count=1` (Go 1.25.13) | 13/13 passed |
| `npm run check && npm test` (js-xdr-adapter) | 11/11 passed |
| `cargo fmt --check && cargo check --locked && cargo test --locked` (rust-xdr-adapter) | 9/9 passed |
| `mdbook build` (v0.5.4) | 0 warnings |
| `workbench-worker help` / `version` | `workbench-worker dev (sdk v0.9.0)` |
| CI on `main` (run `51013909528`) | SUCCESS |
| CI mdBook (run `51013909356`) | SUCCESS |
