# Phase 9 Unit 7: Final Evidence Review and Scope Decision Package

- **Repository:** `LedgerWorkbench/stellar-integrity-workbench`
- **Branch:** `feat/phase9-operation-conformance`
- **Reviewed HEAD:** `196de7efd97a7cea9734893febdcbc246d92cf78`
- **Date:** 2026-12-03
- **Status:** Unit 7 **OPEN** — Project-owner scope decision required (do not proceed to Unit 8 without explicit sign-off or additional retrieval).

---

## 1. Purpose and Verification Provenance

This document consolidates the verified evidence, unresolved retrieval gaps, and formal scope decision options for **Phase 9, Unit 7: Authentic Historical Parity Verification**.

To maintain strict auditability, this package separates:
1. **Directly verified in this review session:**
   - Git state: local `HEAD` and `origin/feat/phase9-operation-conformance` confirmed at `196de7efd97a7cea9734893febdcbc246d92cf78` with a clean working tree.
   - Timeout reversion commit `3d72b4e68838afa8ccd078b1d7d9c790bd9fef1a`: confirmed via `git show` to revert only the 2 lines in `cmd/workbench-worker/op_compare_test.go` (`TestWorker_RunOps1_GoIngest` and `TestWorker_CompareV1_PopulatesComparisonContext` restored to `adapter.DefaultTimeoutMs`).
   - Progress-document commit `196de7efd97a7cea9734893febdcbc246d92cf78`: confirmed to update `PROJECT-STATUS.md` Unit 7 status, timeout revert, and remaining scope gaps.
   - Historical parity test (`cmd/workbench-worker/op_compare_test.go`, `TestWorker_CompareOps1_HistoricalFixtureFromEnv`): confirmed to assert non-nil `ProjectionSHA256` and `BundleManifestSHA256` across all three adapter runs (`go-ingest`, `js-xdr`, `rust-xdr`) with `TimeoutMs: 60000`.
   - BigQuery CLI availability: `which bq gcloud` confirmed neither `bq` nor `gcloud` is installed in this environment.
   - CI status: `gh run list --branch feat/phase9-operation-conformance --limit 5` returned `no runs found`; commit status for `196de7efd97a7cea9734893febdcbc246d92cf78` returned `{"state": "pending", "total_count": 0}`.
2. **Agent-reported from earlier Unit 7 sessions (recorded in `PROJECT-STATUS.md` and `docs/validation/historical-fixture-inventory.md`, not re-executed in this review):**
   - Local test runs reported as passing: `go test ./... -count=1`, `go test ./cmd/workbench-worker -v -run TestWorker_CompareOps1_HistoricalFixtureFromEnv` (for ledgers `20000000` and `25000000` from `/tmp/unit7_fixtures/`), `cd adapters/js-xdr-adapter && npm run check && npm test` (`11/11`), and `cd adapters/rust-xdr-adapter && cargo fmt --check && cargo check --locked && cargo test --locked` (`9/9`).
   - Authentic historical retrieval and 3-adapter `ops-1` parity results for Ledgers `20000000` and `25000000`, plus negative retrieval probe results for Horizon, Stellar RPC, `stellar-history.json`, and AWS Public Blockchain.

---

## 2. What Is Already Demonstrated by Authentic Historical Fixtures

Two authentic historical ledgers retrieved from AWS Public Blockchain (`s3://aws-public-blockchain/v1.1/stellar/ledgers/pubnet`, MIT-0) satisfy all `ops-1` bounds (`tx_processing <= 32`, `op_result_codes <= 200`, serialized projection `<= 24 KiB`) and achieved full three-adapter `ops-1` parity (`0` diffs):

| Ledger | Protocol | Outer `LCM` | `tx_set` / `tx_processing` | Total Ops | Canonical `ops-1` SHA-256 (All 3 Match) | Reported Worker `ComparisonReportV2` |
|---|---|---|---|---|---|---|
| `20000000` | `10` | `V0` | `25` / `25` | `54` (`CHANGE_TRUST`: 1, `MANAGE_SELL_OFFER`: 41, `PAYMENT`: 3, `SET_OPTIONS`: 9; `txSUCCESS`: 22, `txFAILED`: 3) | `de79298c7cd1a92be418ef9ca26ae5deb1123abc88dcaf5e322dd52f4d08fb46` (`7948` B) | `match` (`0` diffs, `221` field comparisons, `projection_sha256: 01cac381f47be55a63148674266d1dc934706fb7e44c173c35090ff344e026b0`) |
| `25000000` | `11` | `V0` | `14` / `14` | `26` (`MANAGE_SELL_OFFER`: 21, `PAYMENT`: 4, `SET_OPTIONS`: 1; `txSUCCESS`: 12, `txFAILED`: 2) | `7d2a494f956960c8127f08466d42c526062030a833fceae59676b5111adfe387` (`4519` B) | `match` (`0` diffs, `126` field comparisons, `projection_sha256: 154eff0d639b620dc0fb2f3da5a5242921d213b2d0ce0d639bbec730a1e9e693`) |

> [!NOTE]
> Both `20000000` and `25000000` use outer `LedgerCloseMetaV0` and carry `TransactionMetaV4` (normalized by the AWS `v1.1` archive pipeline).

---

## 3. Requirement-by-Requirement Evidence Matrix (Unresolved Items)

| # | Requirement | Current Satisfying Evidence | Sources Investigated & Exact Negative Findings | Remaining Retrieval Options | Requires Billing-Enabled Hubble / External Access? | Complete `LedgerCloseMeta` Necessary? | Current `ops-1` Limits Permit Parity Testing? |
|---|---|---|---|---|---|---|---|
| 1 | **Authentic Operation 25 (`EXTEND_FOOTPRINT_TTL`) fixture** | Synthetic unit/adapter tests only; **no authentic historical fixture** | - **Hubble (`crypto-stellar`):** `bq` / `gcloud` not installed; Query A unexecuted.<br>- **Horizon (`horizon.stellar.org`):** Starts at `59497201`; 0 ops `25` in scanned recent `2,000` ops; scanned `59497201`+ ledgers had `>= 110` txs.<br>- **Stellar RPC (`getLedgers`):** Rolling window `65684137`–`65805097` only; `29000000`/`50500000` returned `-32600`. | Execute bounded Hubble Query A in BigQuery with a user-owned billing project, then fetch the matching ledger's `LedgerCloseMeta` from AWS `v1.1` archive. | **Yes** (Hubble BigQuery requires user-owned GCP billing project). | **Yes** for 3-adapter `decode_ledger_operations` worker parity; tx-level `tx_meta` alone is insufficient for full ledger `ops-1` projection. | **Yes**, provided the located ledger satisfies `tx_processing <= 32`, `op_result_codes <= 200`, and `<= 24 KiB` (enforced by Query A). |
| 2 | **Authentic Operation 26 (`RESTORE_FOOTPRINT`) fixture** | Synthetic unit/adapter tests only; **no authentic historical fixture** | - **Hubble (`crypto-stellar`):** `bq` / `gcloud` not installed; Query A unexecuted.<br>- **Horizon (`horizon.stellar.org`):** Starts at `59497201`; 0 ops `26` in scanned recent `2,000` ops.<br>- **Stellar RPC (`getLedgers`):** Rolling window `65684137`–`65805097` only. | Execute bounded Hubble Query A in BigQuery with a user-owned billing project, then fetch the matching ledger's `LedgerCloseMeta` from AWS `v1.1` archive. | **Yes** (Hubble BigQuery requires user-owned GCP billing project). | **Yes** for 3-adapter `decode_ledger_operations` worker parity. | **Yes**, provided the located ledger satisfies `tx_processing <= 32`, `op_result_codes <= 200`, and `<= 24 KiB` (enforced by Query A). |
| 3 | **Qualifying Protocol 20+ `LedgerCloseMetaV1` or `V2`** | Synthetic tests + oversized historical fixtures (`50489368`, `50500000`, `65695102` all exceed 32-tx cap); **no qualifying `ops-1` fixture** | - **AWS `50310000..50310029`:** All 30 ledgers `>= 35 KB` compressed (above `<= 24 KiB` `ops-1` bound).<br>- **Horizon:** Scanned `59497201`+ and `65695001`+ windows had `0` ledgers with `1..32` txs (all `>= 110` txs).<br>- **RPC `getLedgers`:** Rolling 7-day window only (`65684137`–`65805097`).<br>- **Hubble:** Query B unexecuted (`bq`/`gcloud` absent). | Execute bounded Hubble Query B in BigQuery with a user-owned billing project to locate low-volume (`1..32` txs, `<= 200` ops) Protocol 20+ ledgers, then fetch from AWS `v1.1`. | **Yes** (Hubble BigQuery requires user-owned GCP billing project). | **Yes** for 3-adapter `decode_ledger_operations` worker parity. | **Yes**, if such a low-volume Protocol 20+ ledger exists historically; otherwise **No** under current `32`-tx / `24 KiB` bounds without a scope waiver. |
| 4 | **Authentic `TransactionMetaV0`** | Synthetic unit tests only; **no authentic historical fixture** | - **AWS Public Blockchain `v1.1`:** All retrieved historical captures (`20000000`, `25000000`, `29000000`, etc.) normalize `TransactionMeta` to `V4`.<br>- **`stellar-history.json` (Horizon/Core history archives):** Exposes checkpoint bucket lists, headers, transactions, and results, **not** `LedgerCloseMeta` / `TransactionMeta`. | Access an un-normalized historical `LedgerCloseMeta` archive (e.g., an archival `stellar-core` / Galexie / data-lake store retaining raw pre-normalization `LedgerCloseMeta`) or tx-level `tx_meta` in Hubble (note: Hubble `tx_meta` is per-transaction, not full `LedgerCloseMeta`). | **Yes** (external un-normalized archive or self-hosted historical replay). | **Yes** for full `decode_ledger_operations` parity; Hubble `tx_meta` does not provide outer `LedgerCloseMeta`. | **Yes** for `ops-1` bounds if sourced from early low-volume ledgers, once an un-normalized `LedgerCloseMeta` source is available. |
| 5 | **Authentic `TransactionMetaV1`** | Synthetic unit tests only; **no authentic historical fixture** | - **AWS Public Blockchain `v1.1`:** Normalizes historical captures to `TransactionMetaV4`.<br>- **`stellar-history.json`:** Does not contain `LedgerCloseMeta` / `TransactionMeta`. | Same as `TransactionMetaV0`: requires an un-normalized historical `LedgerCloseMeta` archive or archival Core replay. | **Yes**. | **Yes**. | **Yes**, subject to locating an un-normalized `LedgerCloseMeta` source within `ops-1` bounds. |
| 6 | **Authentic `TransactionMetaV3`** | Synthetic tests + oversized Proto 20+ captures (all normalized to `V4` in AWS `v1.1`); **no qualifying `ops-1` fixture** | - **AWS Public Blockchain `v1.1`:** Normalizes historical captures to `TransactionMetaV4`.<br>- **RPC `getLedgers`:** Rolling 7-day window (`65684137`–`65805097`, current mainnet protocol normalizes/emits `V4`).<br>- **`stellar-history.json`:** Does not contain `LedgerCloseMeta`. | Access an un-normalized Protocol 20–22 `LedgerCloseMeta` archive (pre-`V4` rollout) with `1..32` transactions. | **Yes**. | **Yes**. | **Yes** only if both an un-normalized archive and a `<= 32`-tx Proto 20–22 ledger exist. |

---

## 4. BigQuery Limitation & Retained Bounded Hubble Queries

`bq` and `gcloud` CLI tools are not installed in this environment, and no GCP billing project is configured. Accordingly, **Hubble BigQuery Queries A and B remain unexecuted**. No candidate ledger or result is claimed from Hubble.

Before running either query in an environment with `bq` / `gcloud` and a user-owned billing project, **always run a BigQuery dry-run (`--dry_run`) first** to verify bytes scanned and cost estimate (`LIMIT` does not reduce bytes scanned). Keep the `batch_run_date` partition filter in place.

### Query A — Bounded Operation `25` (`EXTEND_FOOTPRINT_TTL`) and `26` (`RESTORE_FOOTPRINT`) Discovery

```sql
SELECT
  op.ledger_sequence,
  ledger.protocol_version,
  ledger.transaction_count,
  ledger.operation_count AS ledger_operation_count,
  op.id AS operation_id,
  op.type,
  op.type_string,
  op.transaction_id,
  tx.transaction_hash,
  tx.operation_count AS transaction_operation_count,
  tx.tx_envelope,
  tx.tx_meta
FROM `crypto-stellar.crypto_stellar.history_operations` AS op
JOIN `crypto-stellar.crypto_stellar.history_transactions` AS tx
  ON tx.id = op.transaction_id
JOIN `crypto-stellar.crypto_stellar.history_ledgers` AS ledger
  ON ledger.sequence = op.ledger_sequence
WHERE op.batch_run_date >= DATETIME '2024-03-19 00:00:00'
  AND op.type IN (25, 26)
  AND ledger.transaction_count BETWEEN 1 AND 32
  AND ledger.operation_count <= 200
ORDER BY op.ledger_sequence, op.id
LIMIT 100
```

### Query B — Bounded Low-Volume Protocol 20+ Ledger Discovery

```sql
SELECT sequence, protocol_version, transaction_count, operation_count, closed_at
FROM `crypto-stellar.crypto_stellar.history_ledgers`
WHERE batch_run_date >= DATETIME '2024-03-19 00:00:00'
  AND protocol_version >= 20
  AND transaction_count BETWEEN 1 AND 32
  AND operation_count <= 200
ORDER BY sequence DESC
LIMIT 100
```

---

## 5. Project-Owner Scope Decision Options

Unit 7 **cannot** be closed silently because all six items in Section 3 remain unverified against authentic historical `LedgerCloseMeta` inputs. The project owner must choose one of the two paths below:

### Option A — Approve Documented Scope Limitation for Unit 7
Approve closing Unit 7 with the following explicit scope qualification:
- **Authentic historical parity** is established for `ops-1` on Protocol 10 (`20000000`) and Protocol 11 (`25000000`) `LedgerCloseMetaV0` (`TransactionMetaV4` normalized by AWS `v1.1`), with full three-adapter parity (`0` diffs).
- **Operation `25` (`EXTEND_FOOTPRINT_TTL`), Operation `26` (`RESTORE_FOOTPRINT`), Protocol 20+ `LedgerCloseMetaV1`/`V2`, and `TransactionMeta` `V0`/`V1`/`V3`** remain covered by **synthetic unit/conformance fixtures only** in Phase 9, and are explicitly waived as authentic historical `LedgerCloseMeta` requirements for Unit 7 closure due to:
  1. Absence of `bq`/`gcloud` and GCP billing access to query Hubble (`crypto-stellar`).
  2. Normalization of AWS `v1.1/stellar/ledgers/pubnet` historical captures to `TransactionMetaV4`.
  3. Absence of low-volume (`<= 32` txs) Protocol 20+ ledgers in scanned public Horizon/RPC windows.

### Option B — Decline Scope Waiver and Supply Retrieval Access / Fixtures
If the project owner declines Option A, Unit 7 remains open and requires the following before closure:
1. **Billing-enabled Hubble BigQuery execution:** Run bounded Queries A and B (after `--dry_run` cost check) in an environment with `bq`/`gcloud` and a user-owned GCP billing project, then retrieve any qualifying ledgers from AWS `v1.1` and run `TestWorker_CompareOps1_HistoricalFixtureFromEnv` across all three adapters.
2. **Un-normalized `LedgerCloseMeta` source for `TransactionMeta` `V0`, `V1`, and `V3`:** Provide access to an un-normalized historical `LedgerCloseMeta` archive (or archival `stellar-core` replay) containing `TransactionMetaV0`, `TransactionMetaV1`, and `TransactionMetaV3` ledgers within `ops-1` bounds (`<= 32` `tx_processing`, `<= 200` ops, `<= 24 KiB`).
3. **Fresh three-adapter verification:** Commit/record the retrieved fixture provenance in `docs/validation/historical-fixture-inventory.md` and run full three-adapter `ops-1` parity verification plus the full Go/JS/Rust test suites.
