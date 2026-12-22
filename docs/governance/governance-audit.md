# Repository Governance & Policy Audit (Unit B2)

> **Historical snapshot.** This audit was conducted on 2026-12-11 at `main` HEAD `a77f95e7` (PR #8), before governance settings were applied. The findings below (no branch protection, no rulesets, missing community files) were subsequently addressed in PR #13 (ruleset `Protect main` #29261518, community health files, repository metadata). For the current governance posture, see `PROJECT-STATUS.md` Section "Post-Phase-9 Governance Implementation — Unit B2 Follow-Up."

- **Repository:** `LedgerWorkbench/stellar-integrity-workbench`
- **Audited `main` HEAD:** `a77f95e7c5066f6539e9291259d6dfb34f9fca4f` (PR #8 merged `2026-12-11T04:16:53Z`; `Core Engine CI` run #48 `48712041738` `completed` / `success`)
- **Date:** 2026-12-11
- **Mode:** **Read-only audit.** No GitHub repository settings, branch protection rules, rulesets, permissions, or templates were modified.

---

## 1. Branch Protection & Rulesets (`main`)

Inspected via GitHub REST API (`gh api repos/LedgerWorkbench/stellar-integrity-workbench/branches/main/protection`, `/rulesets`, and `/commits/c498e871e717bec03b22cd1466e995b8151a5f60/check-runs`):

| Control | Observed State | Evidence |
|---|---|---|
| Branch protection on `main` | **Not configured** | `GET /branches/main/protection` → `HTTP 404 (Branch not protected)` |
| Repository rulesets | **None** | `GET /rulesets` → `[]` |
| Direct pushes to `main` restricted? | **No** | No protection rule or ruleset restricts direct pushes |
| Pull requests required before merge? | **No** | No required PR rule configured |
| Required approvals / dismiss stale approvals | **Not configured** | No PR review policy configured |
| Force pushes & branch deletion restricted? | **No** | Unrestricted without protection/ruleset |
| Administrators bypass protections | **N/A** | No protections exist to enforce or bypass |
| Required status checks configured? | **No** | No required checks configured |
| Exact GitHub Actions check-run name | **`Go Core Verification`** | Verified from `Core Engine CI` check-runs (`.github/workflows/core-ci.yml`, job `go-core`, `name: Go Core Verification`) |

**Assessment:** The absence of branch protection or a `main` ruleset allows accidental direct pushes, force-pushes, or unverified merges without waiting for `Go Core Verification`. For a solo or small maintainer team, a lightweight ruleset/protection requiring PRs, requiring `Go Core Verification`, and blocking force-pushes/branch deletion protects `main` without deadlocking merges (note: setting required approvals to `>= 1` on a single-maintainer repo would require either a second reviewer or admin bypass).

---

## 2. GitHub Repository Metadata & In-Repo Governance Files

Inspected via `gh api repos/LedgerWorkbench/stellar-integrity-workbench` and `git ls-files`:

| Setting / File | Observed State | Notes |
|---|---|---|
| Visibility | `public` | Verified via API |
| Default branch | `main` | Verified via API |
| License (GitHub detection) | **`Apache-2.0`** (`Apache License 2.0`) | Detected after PR #8 (`a77f95e7`) added canonical root [`LICENSE`](../../LICENSE) |
| Repository description | `null` (empty) | Unset |
| Homepage URL | `null` (empty) | Keep unset until Unit D GitHub Pages is approved and live |
| Repository topics | `[]` (empty) | Unset |
| Issues | `true` (enabled) | Appropriate |
| Wiki | `true` (enabled, unused) | Documentation is maintained in-repo (and planned for mdBook) |
| Discussions | `false` (disabled) | Appropriate unless owner wants community Q&A |
| GitHub Pages | `false` (disabled) | Appropriate until Unit D owner approval |
| Merge methods / branch cleanup | Merge commit `true`, Squash `true`, Rebase `true`; `delete_branch_on_merge: false` | Optionally enable `delete_branch_on_merge` for merged PR branches |
| `SECURITY.md` | **Present** ([`SECURITY.md`](../../SECURITY.md)) | Documents audit status, threat model, controls, isolation limits, and private disclosure |
| `CONTRIBUTING.md` | **Present** ([`CONTRIBUTING.md`](../../CONTRIBUTING.md)) | Documents toolchains, local validation commands, and corpus provenance rules |
| `LICENSE` | **Present** ([`LICENSE`](../../LICENSE)) | Canonical Apache License 2.0 (`11,358` bytes, SHA-256 `cfc7749b96f63bd31c3c42b5c471bf756814053e847c10f3eb003417bc523d30`) |
| `CODE_OF_CONDUCT.md` | **Absent** | Owner decision required |
| `.github/PULL_REQUEST_TEMPLATE.md` | **Absent** | Only `.github/workflows/core-ci.yml` exists under `.github/` |
| `.github/ISSUE_TEMPLATE/` | **Absent** | No bug report or corpus submission templates |

---

## 3. Governance Recommendations & Severity Matrix

| ID | Area | Current Configuration | Gap & Impact | Severity | Recommended Change | Owner Approval Required? |
|---|---|---|---|---|---|---|
| **G-1** | `main` branch protection / ruleset | Unprotected (`404`); `rulesets: []` | Direct pushes, force-pushes, deletions, and merges bypassing CI are permitted | **High** | Enable a `main` ruleset or branch protection requiring PRs, requiring status check **`Go Core Verification`**, blocking force-pushes and branch deletion. Calibrate approval count (`0` or `1` with admin bypass) to avoid solo-maintainer deadlock. | **Yes** |
| **G-2** | Repository description & topics | `description: null`, `topics: []` | Reduced clarity and discoverability on GitHub | **Medium** | Set a factual description (e.g., *"Local-first cross-SDK conformance and regression replay workbench for Stellar LedgerCloseMeta XDR"*) and topics (`stellar`, `xdr`, `conformance`, `go`, `rust`, `nodejs`). | **Yes** |
| **G-3** | Issue & PR templates | No `.github/PULL_REQUEST_TEMPLATE.md` or `.github/ISSUE_TEMPLATE/` | External contributors lack a structured checklist for provenance rules, `gofmt`, and no-binary policy | **Medium** | Add lightweight `.github/PULL_REQUEST_TEMPLATE.md` and `.github/ISSUE_TEMPLATE/` aligned with [`CONTRIBUTING.md`](../../CONTRIBUTING.md) and [`SECURITY.md`](../../SECURITY.md). | **Yes** |
| **G-4** | `CODE_OF_CONDUCT.md` | Absent | Standard expectation for public open-source repositories | **Low** | Decide whether to adopt a standard Code of Conduct (e.g., Contributor Covenant). | **Yes** |
| **G-5** | Unused GitHub Wiki & merged-branch cleanup | `has_wiki: true`, `delete_branch_on_merge: false` | Empty wiki tab can confuse users; merged feature branches accumulate | **Low** | Disable Wiki (docs live in-repo / planned mdBook) and optionally enable `delete_branch_on_merge`. | **Yes** |
| **G-6** | GitHub Pages & Discussions | `has_pages: false`, `has_discussions: false` | Intentionally disabled pending Unit D / community need | **Informational** | Keep `has_pages: false` until Unit D mdBook publishing is reviewed and approved; keep `has_discussions: false` unless desired. | **Yes** (when enabling) |

---

## 4. Explicit Read-Only Confirmation & Unresolved Owner Decisions

- **No GitHub settings were changed** during Unit B2 (`main` protection, rulesets, description, topics, Wiki, Discussions, Pages, visibility, and permissions remain untouched).
- **No templates or `CODE_OF_CONDUCT.md` were added** without explicit owner approval.
- **Owner decisions required before applying governance changes:**
  1. Approve `main` branch protection / ruleset parameters (PR requirement, required check `Go Core Verification`, force-push/deletion block, approval count / admin bypass).
  2. Approve repository description, topics, disabling unused Wiki, and optional `delete_branch_on_merge`.
  3. Approve adding `.github/` PR/issue templates and whether to add `CODE_OF_CONDUCT.md`.
