# Phase 9 Unit 7: Final Evidence Review and Scope Decision Package

- **Repository:** `LedgerWorkbench/stellar-integrity-workbench`
- **Branch:** `feat/phase9-operation-conformance`
- **Reviewed HEAD:** `e16e70fae162d3a5654a5d9969a9a87242fcfb80` (green `Core Engine CI` run `48647635048`, run #27)
- **Date:** 2026-12-10
- **Status:** Unit 7 **FORMALLY COMPLETE.** Phase 9 Unit 8 was subsequently completed and merged into `main` via [PR #4](https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/4) (`ccbd60eb`, 2026-12-10). All Phase 9 Units 0–8 are now integrated into `main`.

---

## 1. Purpose and Verification Provenance

This document consolidates the verified evidence, unresolved retrieval gaps, and formal scope decision options for **Phase 9, Unit 7: Authentic Historical Parity Verification**.

To maintain strict auditability, this package separates:
1. **Independently verified & reproduced in this session:**
   - **Testnet Ledger `5818357` (Operation `25`: `EXTEND_FOOTPRINT_TTL`, Protocol `30` `LedgerCloseMetaV2`):** Re-downloaded from AWS Public Blockchain (`v1.1/stellar/ledgers/testnet/2025-12-18/FFA81BFF--5760000-5823999/FFA7380A--5818357.xdr.zst`), recomputed hashes (`25241` B `.xdr.zst` SHA-256 `26108d1316028d42b42963f61bcfcb22f7ba8f35264e738b2ef6c332f037439f`; `350076` B `lcm_5818357.xdr` SHA-256 `beb49ed5c832db9afbf58daef37f50f7d1691a99bb9cc6cfc966913a99ddfa09`), verified header hash (`b9fdbef4ddcb50ebd91566885027613f17c1f5ceb5af739b73fabdf28634662d`), Op `25` (`tx_index=7` and `tx_index=16`), and reran `TestWorker_CompareOps1_HistoricalFixtureFromEnv` (exit `0`, `158` field comparisons, `0` diffs, `projection_sha256: 857267a2c416313b777adbf6d76b948c437c016d6a551ad2d513fae25b3d72fb`).
   - **Testnet Ledger `6059628` (Operation `26`: `RESTORE_FOOTPRINT`, Protocol `30` `LedgerCloseMetaV2`):** Re-retrieved from `https://soroban-testnet.stellar.org` (`getLedgers` `startLedger=6059628`), recomputed hash (`203264` B `lcm_6059628.xdr` SHA-256 `6f240a6d9bdb35e1d06f7da46a7843bc9b0763bc939ff7a74ca7f2c100841c9f`), verified header hash (`421f0bc85b6ae2c1a26dc6d28063641b98e098ba1d50b94209afc3e8e5090f3f`), Op `26` (`tx_index=17`, `tx_hash=76813c13c087ac3f8a95278da16301fc3bf2d9d429251064dae0fb5b6cf22720`), and reran `TestWorker_CompareOps1_HistoricalFixtureFromEnv` (exit `0`, `180` field comparisons, `0` diffs, `projection_sha256: 661badec5df4aa405655530d90430de2fbdd2b2ca49fd3a6db9048eb214f753f`).
   - **Additional `TransactionMeta` archival checks:** Confirmed `aws-public-blockchain` `v1.0/stellar/` has `0` keys; `v1.1/stellar/ledgers/testnet/2025-06-18/` ledger `703999` is Protocol `23` (`0` txs); `2025-08-14/` ledger `2156494` is Protocol `24` (`TransactionMetaV4`); `which bq gcloud` confirmed neither CLI is installed.
2. **Agent-reported from earlier Unit 7 sessions (recorded in `PROJECT-STATUS.md` and `docs/validation/historical-fixture-inventory.md`, not re-executed in this session):**
   - Pubnet `ops-1` parity results for Ledgers `20000000` and `25000000` and full Go/JS/Rust suite runs (`go test ./... -count=1`, JS `11/11`, Rust `9/9`).
   - GitHub Actions CI status (`no runs found`, commit status `pending` / `0` checks).

---

## 2. What Is Already Demonstrated by Authentic Historical Fixtures

Four authentic historical ledgers (two **Pubnet**, two **Testnet**) satisfy all `ops-1` bounds (`tx_processing <= 32`, `op_result_codes <= 200`, serialized projection `<= 24 KiB`) and achieved full three-adapter `ops-1` parity (`0` diffs):

| Ledger | Network | Protocol | Outer `LCM` | `tx_set` / `tx_processing` | Total Ops | Canonical / Worker `projection_sha256` (All 3 Match) | Worker `ComparisonReportV2` |
|---|---|---|---|---|---|---|---|
| `20000000` | Pubnet (AWS `v1.1`, agent-reported) | `10` | `V0` | `25` / `25` | `54` | `01cac381f47be55a63148674266d1dc934706fb7e44c173c35090ff344e026b0` | `match` (`0` diffs, `221` field comparisons) |
| `25000000` | Pubnet (AWS `v1.1`, agent-reported) | `11` | `V0` | `14` / `14` | `26` | `154eff0d639b620dc0fb2f3da5a5242921d213b2d0ce0d639bbec730a1e9e693` | `match` (`0` diffs, `126` field comparisons) |
| `5818357` | **Testnet** (AWS `v1.1`, reproduced `2026-12-03`) | `30` | `V2` | `20` / `20` | `20` (incl. **Op `25`** x2) | `857267a2c416313b777adbf6d76b948c437c016d6a551ad2d513fae25b3d72fb` | `match` (`0` diffs, `158` field comparisons) |
| `6059628` | **Testnet** (`soroban-testnet` RPC, reproduced `2026-12-03`) | `30` | `V2` | `23` / `23` | `22` (incl. **Op `26`** x1) | `661badec5df4aa405655530d90430de2fbdd2b2ca49fd3a6db9048eb214f753f` | `match` (`0` diffs, `180` field comparisons) |

> [!NOTE]
> `5818357` and `6059628` are authentic **Testnet** (`Test SDF Network ; September 2015`) network captures, **not Pubnet** captures. All four historical fixtures carry `TransactionMetaV4`.

---

## 3. Requirement-by-Requirement Evidence Matrix (Unresolved Items)

| # | Requirement | Current Satisfying Evidence | Sources Investigated & Exact Negative Findings | Remaining Retrieval Options | Requires Billing-Enabled Hubble / External Access? | Complete `LedgerCloseMeta` Necessary? | Current `ops-1` Limits Permit Parity Testing? |
|---|---|---|---|---|---|---|---|
| 1 | **Authentic Operation 25 (`EXTEND_FOOTPRINT_TTL`) fixture** | **Satisfied on Testnet** (`5818357`, `0` diffs across all 3 adapters, reproduced `2026-12-03`); **not yet retrieved on Pubnet** | - **Testnet Galexie `v1.1`:** Retrieved & verified `5818357` (2 successful Op `25` txs).<br>- **Pubnet Hubble / Horizon / RPC:** `bq`/`gcloud` absent; Pubnet Horizon/RPC windows had no qualifying `<= 32`-tx Op `25` ledger. | Accept Testnet `5818357` for Unit 7 Op `25` parity, OR run Hubble Query A for a Pubnet capture. | **No** for Testnet (`5818357` already retrieved); **Yes** if Pubnet-only capture is required. | **Yes** (satisfied by `lcm_5818357.xdr`). | **Yes** (`5818357` satisfies all `ops-1` bounds). |
| 2 | **Authentic Operation 26 (`RESTORE_FOOTPRINT`) fixture** | **Satisfied on Testnet** (`6059628`, `0` diffs across all 3 adapters, reproduced `2026-12-03`); **not yet retrieved on Pubnet** | - **Testnet RPC `getLedgers`:** Retrieved & verified `6059628` (1 successful Op `26` tx).<br>- **Pubnet Hubble / Horizon / RPC:** `bq`/`gcloud` absent; Pubnet Horizon/RPC windows had no qualifying `<= 32`-tx Op `26` ledger. | Accept Testnet `6059628` for Unit 7 Op `26` parity, OR run Hubble Query A for a Pubnet capture. | **No** for Testnet (`6059628` already retrieved); **Yes** if Pubnet-only capture is required. | **Yes** (satisfied by `lcm_6059628.xdr`). | **Yes** (`6059628` satisfies all `ops-1` bounds). |
| 3 | **Qualifying Protocol 20+ `LedgerCloseMetaV1` or `V2`** | **Satisfied on Testnet `LedgerCloseMetaV2`** (`5818357` and `6059628`, Protocol `30`, reproduced `2026-12-03`); **no qualifying Pubnet `ops-1` fixture** | - **Testnet:** Both `5818357` and `6059628` are Protocol `30` `LedgerCloseMetaV2` within `ops-1` bounds.<br>- **Pubnet:** `50310000..50310029`, Horizon, and RPC had no `<= 32`-tx P20+ ledger; Hubble Query B unexecuted. | Accept Testnet `5818357`/`6059628` for Protocol 20+ `LedgerCloseMetaV2`, OR run Hubble Query B for Pubnet `V1`/`V2`. | **No** for Testnet `V2`; **Yes** if Pubnet-only `V1`/`V2` is required. | **Yes** (satisfied by `5818357` & `6059628`). | **Yes** (`5818357` & `6059628` satisfy all `ops-1` bounds). |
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

Unit 7 **cannot** be closed silently because items 4–6 (`TransactionMeta` `V0`, `V1`, `V3`) remain unverified against authentic historical `LedgerCloseMeta` inputs (and Ops `25`/`26` + `LedgerCloseMetaV2` are verified on **Testnet**, not Pubnet). The project owner must choose one of the two paths below:

### Option A — Approve Documented Scope Limitation for Unit 7
Approve closing Unit 7 with the following explicit scope qualification:
- **Authentic historical parity** is established for `ops-1` on Pubnet Protocol `10` (`20000000`) and Protocol `11` (`25000000`) `LedgerCloseMetaV0`, and on Testnet Protocol `30` (`5818357` for Operation `25` and `6059628` for Operation `26`) `LedgerCloseMetaV2`, with full three-adapter parity (`0` diffs).
- **`TransactionMeta` `V0`/`V1`/`V3`** (and Pubnet-only captures of Ops `25`/`26` and `LedgerCloseMetaV1`) remain covered by **synthetic unit/conformance fixtures only** in Phase 9, and are explicitly waived as authentic historical `LedgerCloseMeta` requirements for Unit 7 closure due to:
  1. Normalization of AWS `v1.1/stellar/ledgers/{pubnet,testnet}` historical captures to `TransactionMetaV4` (and `v1.0/stellar/` having `0` keys).
  2. Absence of `bq`/`gcloud` and GCP billing access to query Hubble (`crypto-stellar`).
  3. Absence of `LedgerCloseMeta` in `stellar-history.json` and 7-day/120,960-ledger retention in public RPC `getLedgers`.

### Option B — Decline Scope Waiver and Supply Retrieval Access / Fixtures
If the project owner declines Option A, Unit 7 remains open and requires the following before closure:
1. **Un-normalized `LedgerCloseMeta` source for `TransactionMeta` `V0`, `V1`, and `V3`:** Provide access to an un-normalized historical `LedgerCloseMeta` archive (or archival `stellar-core` replay, kept separate from Core-generated test goldens) containing `TransactionMetaV0`, `TransactionMetaV1`, and `TransactionMetaV3` ledgers within `ops-1` bounds (`<= 32` `tx_processing`, `<= 200` ops, `<= 24 KiB`).
2. **Billing-enabled Hubble BigQuery execution (if Pubnet-only Ops `25`/`26` or `LedgerCloseMetaV1` is required):** Run bounded Queries A and B (after `--dry_run` cost check) in an environment with `bq`/`gcloud` and a user-owned GCP billing project, then retrieve qualifying Pubnet ledgers from AWS `v1.1`.
3. **Fresh three-adapter verification:** Record retrieved fixture provenance in `docs/validation/historical-fixture-inventory.md` and run `TestWorker_CompareOps1_HistoricalFixtureFromEnv` plus the full Go/JS/Rust test suites.


## 6. Captive Core Historical Replay Investigation (2026-12-03)

**Finding:** The pinned repository dependency `github.com/stellar/go-stellar-sdk v0.9.0` includes a Captive Core backend that can prepare a bounded historical ledger range and return the complete `xdr.LedgerCloseMeta` for each ledger. Its `CaptiveCoreTomlParams.EmitVerboseMeta` option is hazardous for this task: when true, the SDK enables verbose metadata options and, on a sufficiently recent Core binary, can enable `BACKFILL_STELLAR_ASSET_EVENTS`. That flag causes transactions in protocols <=22 to emit `TransactionMetaV4`, defeating the historical-variant retrieval goal.

**Required replay configuration:**
- Use the repository-pinned `github.com/stellar/go-stellar-sdk v0.9.0` API and a Stellar Core binary that supports the historical protocol range.
- Set `EmitVerboseMeta: false`, `EmitUnifiedEvents: false`, and `EmitUnifiedEventsBeforeProtocol22: false` explicitly.
- Set `BackfillRestoreMeta` to an explicit pointer to `false`; this avoids the SDK's default behavior of enabling `BACKFILL_RESTORE_META` for sufficiently recent Core versions. This flag is separate from the metadata-version selector, but must be controlled for reproducibility.
- Ensure the generated TOML has `EMIT_CLASSIC_EVENTS=false`, `BACKFILL_STELLAR_ASSET_EVENTS=false`, and `BACKFILL_RESTORE_META=false`. Inspect the marshaled TOML before starting Core; do not rely on implicit defaults.
- Configure the network passphrase and trusted history archive URLs. Prepare a bounded range and retrieve each ledger's complete `LedgerCloseMeta` in ascending order. The SDK documentation warns that bounded Captive Core ranges currently require a full-trust history archive.
- Persist each returned LCM as raw XDR, then inspect its nested `TransactionMeta` discriminants before running the existing historical parity test.

**Version-targeting guidance:**
- CAP-0001 introduced `TransactionMetaV1` for the sequence-number change; pre-CAP-0001 ledgers are candidates for `TransactionMetaV0`, while later pre-Soroban ledgers are candidates for `V1`.
- Protocols 20–22 are the target era for `TransactionMetaV3`; Protocol 23+ emits V4 by default.
- The protocol-era mapping is a candidate-selection guide, not a substitute for inspecting every nested XDR discriminant. The protocol version does not by itself prove that a ledger contains a desired TransactionMeta variant.

**Verified source inspection (not a replay execution):**
- Repository `go.mod` pins `github.com/stellar/go-stellar-sdk v0.9.0`.
- Inspected `ingest/ledgerbackend/toml.go` at SDK tag `v0.9.0`: `EmitVerboseMeta` can enforce event-emission/backfill settings; `BackfillRestoreMeta` defaults to true when Core protocol support meets the SDK threshold unless explicitly overridden.
- Stellar Core example configuration documents `BACKFILL_STELLAR_ASSET_EVENTS=false` as the default and explains that enabling it makes protocols <=22 emit `TransactionMetaV4`.
- Stellar's Captive Core documentation describes historical bounded-range replay and complete per-ledger LCM delivery.

**Execution status:** No Captive Core binary was available in this review environment and no historical range was replayed. No new fixture, hash, or parity result is claimed. Unit 7 remains **OPEN** pending actual V0, V1, and V3 captures and three-adapter parity.

**Exact next execution task:** Run a bounded-range Captive Core retrieval using the explicit configuration above. Start with a narrow pre-CAP-0001 range for V0, a post-CAP-0001/pre-Protocol-20 range for V1, and a Protocol 20–22 range for V3. Inspect the actual nested discriminants, filter to the existing ops-1 bounds, persist authentic LCM XDR and provenance, then run `TestWorker_CompareOps1_HistoricalFixtureFromEnv` on each qualifying capture.


---

## 7. Additional Historical Ledger-Header Chain Calibration (2026-12-08)

This section records a bounded Stellar Core header-chain verification experiment. It is supporting operational evidence only and is **not** evidence of authentic historical `LedgerCloseMeta` or nested `TransactionMeta` fixture coverage.

### 7.1 Execution identity and trust chain

- Stellar Core binary: `/usr/bin/stellar-core`.
- Version: `stellar-core 30.0.0`.
- Source commit: `0e49751aa9ddf892302cca02cea7f3f5d97df9f1`.
- Repository branch / HEAD during the operator-reported runs: `feat/phase9-operation-conformance` / `04ea08fb5611e0abb83f2bdb2aad1ccd0a6459d1`.
- Segment 1 was anchored to the live-SCP-authenticated checkpoint at ledger `65890239`, hash `16272b859f204e84de7df493caa6eab354fbf86a23af5ac37c18e2104e459f91`.
- Segment 1 produced the next lower verified checkpoint at ledger `65824767`, hash `0fc06df7e4cda14b8d72691086016335533afbd5d323e60285b66ccbc542a692`.
- Segment 2 used ledger `65824767` and that exact hash as its incoming trust anchor.

### 7.2 Bounded run results

| Measure | Segment 1 | Segment 2 |
|---|---:|---:|
| Directory | `/tmp/unit7_bench_65536` | `/tmp/unit7_bench_65536_second` |
| Inclusive header range | `65824704..65890239` | `65759232..65824767` |
| Headers verified | `65,536` | `65,536` |
| Checkpoint files | `1,024` | `1,024` |
| Verification batches | `16` | `16` |
| Wall time | `69.98s` | `65.51s` |
| CPU user / system | `134.65s / 34.07s` | `125.76s / 31.17s` |
| Peak RSS | `37,436 KB` | `36,520 KB` |
| Swap | `0` | `0` |
| Disk used | `8.6 MB` | `9.2 MB` |
| Warnings / errors | `0 / 0` | `0 / 0` |
| Exit code | `0` | `0` |
| Output entry count | `1,024` | `1,024` |
| Output SHA-256 | `984c1ed15b35ee50c3f39425140e705098a9e7856af0265652ae33cdf30a11c0` | `1ba4860bbf0e5fd44e699f61bd15c80981e45cff5efdfd858fc5e0c95a6bc9bc` |

Segment 2's lowest output checkpoint was ledger `65759295`, hash `673a523cdf19fb505eb50a227d3c4a4dfc65de5a489b7fdd1b8122ce75c7758f`.

### 7.3 Corrected aggregate coverage

The inclusive ranges overlap on exactly 64 headers: `65824704..65824767`.

- Total header verifications performed: `131,072`.
- Unique consecutive headers covered: `131,008`.
- Union range: `65759232..65890239`.

The 64-header overlap is intentional and establishes the adjacent segment boundary. Do not report 131,072 unique headers.

### 7.4 What the experiment verifies

The operator's Core logs reportedly show 1,024 per-ledger trusted-hash checks and 16 completed batches for each run. Source inspection of `VerifyLedgerChainWork::verifyHistoryOfSingleCheckpoint` at Core commit `0e49751aa9ddf892302cca02cea7f3f5d97df9f1` identifies checks for each header's SHA-256, previous-header hash linkage, contiguous sequence numbers, and the trusted checkpoint endpoint.

This is a historical **ledger-header chain** verification result. It does not validate complete historical `LedgerCloseMeta` payloads, nested `TransactionMeta` discriminants, or three-adapter `ops-1` parity. It therefore does not resolve requirements 4–6 in the evidence matrix above.

### 7.5 Provenance and status

The run metrics, log counts, and output hashes in this section were supplied in the operator's execution report. The JSON outputs and raw Core logs remain in the operator's local `/tmp` directories and were not committed. No code, fixtures, persistent Core configuration, or GitHub issues were changed by the benchmark.

A prior environment check on 2026-12-03 found no Core binary; the later operator-reported environment used for this header-only benchmark has `stellar-core 30.0.0`. That later availability does not by itself establish a working Captive Core historical replay setup or a suitable full-trust archive.

**Unit 7 remains OPEN.** The authentic `TransactionMetaV0`, `V1`, and `V3` full-ledger capture gaps remain unresolved. Option A has not been approved, and Unit 8 must not start.

**Exact next task:** Obtain qualifying un-normalized complete `LedgerCloseMeta` captures through a suitable archival source or bounded Captive Core replay with the explicit safe TOML settings, inspect actual nested `TransactionMeta` variants, enforce `ops-1` limits, and run three-adapter historical parity. Otherwise, request explicit owner decision on Option A. 


---

## 8. Captive Core Retrieval Attempt and Core 30 Variant Limitation (2026-12-08)

This section records the operator-reported Captive Core attempt against the SDF Pubnet history archive. It distinguishes the successful V2 parity result from the still-missing authentic V0/V1/V3 fixtures.

### 8.1 Safe configuration and retrieval identity

- Stellar Core: `30.0.0`, source commit `0e49751aa9ddf892302cca02cea7f3f5d97df9f1`.
- Pinned SDK: `github.com/stellar/go-stellar-sdk v0.9.0`.
- Pubnet history archive: `https://history.stellar.org/prd/core-live/core_live_001`.
- Generated TOML explicitly set `EMIT_CLASSIC_EVENTS=false`, `BACKFILL_STELLAR_ASSET_EVENTS=false`, and `BACKFILL_RESTORE_META=false`; SDK parameters also disabled verbose metadata and unified events and used strict TOML generation.
- Replay used an isolated storage directory under `/tmp/unit7_captive_core/`. No repository files or persistent Core configuration were changed.

### 8.2 Ledger 19000063: authentic LCM retrieved, but V0 requirement not met

- Retrieval: `BoundedRange(19000063, 19000063)`; reported duration `8m11.195s`.
- Network / protocol: Pubnet / Protocol `9`.
- Outer XDR: `LedgerCloseMetaV0` containing `TransactionSetV0`.
- Raw XDR: `13,468` bytes; SHA-256 `99b07b06b71a4bbc398d21c1930551ce64674f3f044d0187f67a84390876975f`.
- Direct inspector: `9` transactions, `9` `tx_processing` entries, `18` operations, and nested `TransactionMetaV2: 9`. The fixture meets the existing transaction/operation-count limits, but it is **not** a TransactionMetaV0 fixture.
- Three-adapter historical `ops-1` worker test reportedly exited `0`: `runs=3`, `field_comparisons=88`, `discrepancies=0`, projection SHA-256 `096dec4f3d81e557baa984548b096cf54388827d92abdf669624aea7da26c0c3`. This proves parity for this V2 capture only.
- The operator reports that the LCM header hash `bfe10a1f1ae6c8a6b59df3f8e68111766380ded482d574d6f4adfa00d197cad0` matched the corresponding `ledger-0121eaff.xdr.gz` history-archive header. However, the SDK Captive Core `BoundedRange` path did not invoke catchup with `--trusted-checkpoint-hashes`. The header match is useful corroboration, but this attempt should not be represented as a complete independent trusted-checkpoint verification of the LCM payload.

### 8.3 Why Core 30 cannot supply V0/V1

The operator inspected Stellar Core source at commit `0e49751aa9ddf892302cca02cea7f3f5d97df9f1`, including `src/transactions/TransactionMeta.cpp` and `TransactionMetaBuilder::TransactionMetaWrapper`. The source explicitly states that Core no longer supports TransactionMeta variants `0` and `1`; the builder switches only among variants `2`, `3`, and `4`.

Consequences:
1. Replaying Protocol 9 with Core 30 and the tested backfill-disabled configuration produced V2, not V0.
2. Repeating the same Core 30 replay for the previously sampled Protocol 10/11 candidates is not a useful next step. Under this Core build, those replays would not establish V0 or V1 coverage.
3. Authentic V0/V1 full-ledger fixtures now require an archive that retained raw complete LCM XDR before normalization, or an appropriate historical Core release capable of emitting those variants. No such source or compatible historical replay environment has yet been demonstrated.

### 8.4 Remaining V3 candidate search

Core 30 can emit TransactionMetaV3 for Protocols 20–22 with backfill disabled. The operator sampled Pubnet checkpoint windows `50310015..50312063` (reported minimum transaction count: 56) and ledger `56200063` (119 transactions); none met the `<=32` transaction ceiling. This is only a limited sample and does not prove that no qualifying Protocol 20–22 ledger exists.

### 8.5 Execution limits and current decision

- A separate Gemini API request returned HTTP 503 due to unavailable model capacity. This did not invalidate the local Stellar Core or Go test results.
- No qualifying V0, V1, or V3 capture was retrieved in this attempt.
- No repository files, branches, commits, PRs, issues, or persistent Core configuration were modified by the operator's local investigation.
- The results above are operator-reported; the raw XDR and logs remain in the operator's local temporary directory and have not been independently re-downloaded or inspected in this repository session.

**Unit 7 remains OPEN.** Option A remains unapproved. Unit 8 must not start.

**Next retrieval decision:** Do not use Core 30 again for V0/V1. Investigate a verifiable archive of raw pre-normalized complete LCM XDR or a historically appropriate Core release for those variants. Continue V3 discovery with a wider bounded candidate strategy that does not incur unapproved BigQuery costs. If no credible retrieval route can be established, present Option A to the project owner for an explicit decision.


---

## 9. Historical Core Release Feasibility Finding (2026-12-08)

### 9.1 Structural V0/V1 boundary

The operator's read-only survey of Stellar Core release tags and source reports this sequence:

- Core v9.x through v9.2.x: constructs TransactionMeta V0, but has no METADATA_OUTPUT_STREAM or complete LedgerCloseMeta output.
- Core v10.x through v12.1.x: constructs TransactionMeta V1, but has no METADATA_OUTPUT_STREAM or complete LedgerCloseMeta output.
- Core v12.2.0: switches to constructing TransactionMeta V2; complete LCM output is still absent.
- Core v12.3.0: introduces METADATA_OUTPUT_STREAM and the LedgerCloseMeta XDR union, after the switch to V2.
- Core v20.x through v22.x: emits V3 for Protocols 20–22 and supports complete LCM output.
- Core v30.0.0: supports V2/V3/V4 output according to protocol and backfill configuration, but not V0/V1.

**Finding:** On the reported release/source evidence, no released Stellar Core version emitted a complete network-derived LedgerCloseMeta containing nested TransactionMetaV0 or TransactionMetaV1. The V0/V1 requirement as currently written (complete historical LCM input) is therefore structurally impossible through released Core history replay. Building older Core versions will not solve it: those versions can produce per-transaction V0/V1 metadata, but predate complete LCM output.

The tag-by-tag source findings and line references are from the operator's report. They have not been independently rebuilt or re-executed in this repository session; retain that provenance distinction until the relevant tagged source excerpts are attached or independently reviewed.

### 9.2 Per-transaction metadata is a different possible scope

Hubble's per-transaction tx_meta (or another authentic transaction-level metadata archive) may permit testing historical V0/V1 decoding and projection at the transaction level. It is **not** a complete LedgerCloseMeta, does not exercise the full-ledger decode_ledger_operations path, and cannot be counted as satisfying the existing full-LCM requirement without an explicit scope change.

The owner must choose whether to:
1. Waive authentic complete-LCM V0/V1 coverage as impossible because those LCM records were never emitted; or
2. Redefine V0/V1 historical coverage as authentic per-transaction metadata tests, documenting the reduced coverage and keeping complete-LCM parity as a separate requirement.

No owner choice is recorded or implied here.

### 9.3 TransactionMetaV3 remains retrievable in principle

The operator's investigation identifies Protocols 20–22 as the complete-LCM V3 era and Core 30.0.0 with backfill disabled as a viable replay implementation. Earlier sampled candidate windows did not meet the <=32 transaction bound, but that sample is not exhaustive.

A proposed zero-cost discovery route is to inspect SDF history archive transactions-*.xdr.gz checkpoint files using bounded HTTP HEAD requests, then selectively download and parse the smallest files to locate ledgers satisfying all existing limits:
- tx_processing <= 32
- total operations <= 200
- canonical projection <= 24 KiB

This route is a **proposal, not yet verified**. Before scaling it, establish the exact checkpoint-file naming/indexing scheme, map entries to ledger sequences, and prove that transaction and operation counts can be derived without fetching unrelated history. Do not infer individual ledger counts from compressed file size alone.

### 9.4 Trust and reproducibility

A matching ledger-header hash is not sufficient to authenticate the complete LCM's tx_processing metadata. For a final V3 fixture, the Core replay must derive the LCM from a trusted checkpoint and authenticated ledger contents. Retain:
- The trusted checkpoint and the chain-verification evidence leading to it.
- The exact Core binary version and source commit.
- The exact replay arguments and inspected TOML.
- Raw LCM XDR, byte length, SHA-256, and inspector output.
- Core logs and the three-adapter parity report.

The reported estimate of approximately 2.1–2.2 hours to verify the chain from the recent calibrated range to the Protocol 22 era is an extrapolation, not an executed verification. It must be recalculated against actual range boundaries and measured throughput before execution.

### 9.5 Current decision and next task

Unit 7 remains **OPEN**. The owner has not approved a waiver or scope redefinition. Unit 8 has not started.

**Exact next task:** Validate and execute the bounded, zero-cost SDF archive candidate-discovery method for Pubnet Protocols 20–22. Determine whether any qualifying ledger meets all ops-1 limits. Separately, obtain explicit owner direction on whether V0/V1 full-LCM coverage is waived or redefined as per-transaction metadata coverage. No BigQuery query, broad replay, or Unit 8 work is authorized by this finding.

---

## 10. Project-Owner Scope Decision & Authorized `TransactionMetaV3` Plan (2026-12-09)

The project owner has explicitly approved the following Unit 7 decisions:

1. **Complete-`LCM` `TransactionMetaV0` & `TransactionMetaV1` Waived:** Authentic complete-`LedgerCloseMeta` `V0` and `V1` coverage is waived because no released Stellar Core version emitted complete `LCM` containing `V0` or `V1` (`LedgerCloseMeta` was introduced in `v12.3.0` after `v12.2.0` moved to `V2`). Synthetic `V0`/`V1` coverage remains in place.
2. **Per-Transaction `V0`/`V1` Alternative Deferred:** Unit 7 `V0`/`V1` coverage is **not** redefined as per-transaction `tx_meta` testing; any per-transaction metadata testing is deferred to a possible future phase.
3. **Authorized `TransactionMetaV3` Complete-`LCM` Target:** Proceed with authentic `TransactionMetaV3` complete-`LCM` verification on **Pubnet ledger `50496895`** (Protocol `20`, `26` transactions, `83` operations, checkpoint boundary `50496895 % 64 == 63`; `transactions-0302857f.xdr.gz` `1,602,201` B SHA-256 `d3e5f52713a4f8efc14264db74b8c804003da00d213c84b91bd3ca77ab57d99f`; `ledger-0302857f.xdr.gz` `15,020` B SHA-256 `18397ab48a05f95cbc942d2d8969a693dca4442c3188723f422824465bbb7ddf`).
4. **Authorized Bounded Trusted-Checkpoint Verification:** Verify the SCP-anchored checkpoint chain downward from `65759295` to `50496895` (`15,262,400` ledgers / `238,475` checkpoints; estimated `4.2–4.5` hours) in resumable `~1–2M`-ledger segments, preserving each segment's logs and verified JSON, validating overlap/continuity, and **stopping for review before single-ledger Core replay**.
5. **Unit 7 Closure Requirements:** Unit 7 remains **OPEN** (Unit 8 must not begin) until:
   - Checkpoint `50496895` is cryptographically authenticated via the SCP-chained `verify-checkpoints` segments and reviewed.
   - Conditional Core `30.0.0` non-backfill single-ledger replay (`EMIT_CLASSIC_EVENTS=false`, `BACKFILL_STELLAR_ASSET_EVENTS=false`, `BACKFILL_RESTORE_META=false`) produces complete `LedgerCloseMeta` XDR for `50496895`.
   - Direct XDR inspection confirms Protocol `20`, nested `TransactionMetaV3`, `tx_processing <= 32`, total operations `<= 200`, and canonical `ops-1` projection `<= 24,576` bytes.
   - Three-adapter parity (`TestWorker_CompareOps1_HistoricalFixtureFromEnv` across `go-ingest`, `js-xdr`, `rust-xdr`) passes with `0` discrepancies and all evidence is recorded in the repository.

**Superseded next task (completed in Section 11 below):** Executed the authorized bounded trusted-checkpoint verification from `65759295` down to `50496895`, completed Step 5 single-ledger replay and XDR inspection, reconciled the Core `85` vs. `83` operation count, and passed Step 6 three-adapter parity.

---

## 11. Completed Authentic `TransactionMetaV3` Verification & Unit 7 Closure (Pubnet Ledger `50496895`, 2026-12-10)

### 11.1 SCP-Anchored Trusted-Checkpoint Verification (`65890239 → 50496895`) & Recorded Deviations

- **Chain verification (operator-reported, read-only audited and approved by owner):** `13` continuous `stellar-core verify-checkpoints` segments (`3` calibration/initial segments + `10` downward segments `seg_01`–`seg_10`) chained downward from the live SCP-authenticated trust anchor ledger `65890239` (hash `16272b859f204e84de7df493caa6eab354fbf86a23af5ac37c18e2104e459f91`) to target checkpoint ledger **`50496895`** (authenticated hash **`3bd69b0d3584f89f1fbc2b676ef7f771ac3e07f610f2206af23ea26bcca44682`**), covering `240,522` unique checkpoints (`15,393,408` ledger headers) with `0` verification errors and exact boundary sequence/hash continuity across all adjacent segments.
- **Recorded deviations and artifact-retention notes (disclosed without concealment):**
  1. Segments `seg_04`–`seg_10` executed with `MAX_CONCURRENT_SUBPROCESSES=64` (execution deviation approved for throughput; not repeated in Step 5).
  2. In `seg_10`, the wrapper script omitted `seg_10/DONE` and the `seg_10` entry in `summary.json` after two transient `FT SCV 1` `History ERROR` lines, while `seg_10/verified.json` and Core's own verification completed with exit `0` and passed the read-only continuity audit.
  3. An overnight host reboot (`2026-12-09` → `2026-12-10`) cleared `/tmp`, removing `/tmp/unit7_v3_auth/` (including `seg_10/verified.json`) and earlier `/tmp` replay attempts. Those cleared `/tmp` files were not fabricated or silently recreated.

### 11.2 Step 5: Bounded Non-Backfill Core `30.0.0` Replay & Direct XDR Verification

- **Core binary & trust enforcement:** `/usr/bin/stellar-core` `30.0.0` (source commit `0e49751aa9ddf892302cca02cea7f3f5d97df9f1`, protocol `30`). Direct source inspection confirmed `--trusted-hash` (`src/main/CommandLine.cpp:477-513`) populates the identical `CatchupConfiguration({ledger, hash}, count, mode)` pair as `--trusted-checkpoint-hashes` (`src/main/CommandLine.cpp:834-867`), enforced by `VerifyLedgerChainWork::verifyLastLedgerInCheckpoint` (`src/catchup/VerifyLedgerChainWork.cpp:61-85, 401`, aborting with `VERIFY_STATUS_ERR_BAD_HASH` on mismatch).
- **Replay configuration & execution (external persistent scratch dir, outside repo):**
  - Command: `stellar-core catchup 50496895/1 --trusted-hash 3bd69b0d3584f89f1fbc2b676ef7f771ac3e07f610f2206af23ea26bcca44682 --metadata-output-stream .../meta_stream.xdr --output-file .../catchup_info.json`
  - Inspected `replay.cfg` (`1,682` B, SHA-256 `cbdd5e2f9d749c9d3cf46d2418e053dd2bb464c5dd279bde03d0c770ffb05c53`): `EMIT_CLASSIC_EVENTS = false`, `BACKFILL_STELLAR_ASSET_EVENTS = false`, `BACKFILL_RESTORE_META = false`, default concurrency (`MAX_CONCURRENT_SUBPROCESSES` unset).
  - Attempts 1 (`3600s` timeout at `20/21` buckets) and 2 (`7200s` timeout at `82%` of on-disk SQLite `Bucket-apply` after all `21/21` buckets / `9.69 GB` verified with `0` errors) were preserved in `attempt1_timeout_3600s/` and `attempt2_timeout_7200s/`. Attempt 3 reused Attempt 2's 21 Core-verified SDF buckets (re-verified by Core against ledger `50496831`'s bucket list hash and `--trusted-hash`) with `DATABASE = "sqlite3://:memory:"`, completing in `55:14.63` (peak RSS `2,359,732 KiB`, `0` swaps, `0` Core errors, exit `0`).
- **Verified raw `LedgerCloseMeta` (`lcm_50496895.xdr`, external to repository):**
  - Raw XDR size: **`113,488` bytes**
  - Raw XDR SHA-256: **`cfa5e4011fcfc62b17be8e49053d2ea9aed68f258d1866a8daf2e12cf9a6957f`**
  - Network / Ledger / Protocol: Pubnet (`Public Global Stellar Network ; September 2015`) / **`50496895`** / **Protocol `20`** (`closeTime: 1708677675`)
  - Header hash (entry & recomputed SHA-256): **`3bd69b0d3584f89f1fbc2b676ef7f771ac3e07f610f2206af23ea26bcca44682`** (exact match to authenticated checkpoint and `catchup_info.json`)
  - Outer variant: **`LedgerCloseMetaV1`** (`V1`)
  - Nested `TransactionMeta`: **`26` `TransactionMetaV3` records (`100%`)**, zero `V4` normalization
  - `tx_processing`: **`26`** (`<= 32` — PASS)
  - Actual operations & operation results: **`83`** (`<= 200` — PASS)
  - Canonical `ops-1` projection size: **`9,479` bytes** (`<= 24,576` — PASS)

### 11.3 Core `85` vs. XDR `83` Operation-Count Reconciliation (No Mismatch)

Direct inspection of Core `30.0.0` (`0e49751aa9ddf892302cca02cea7f3f5d97df9f1`) and `lcm_50496895.xdr` reconciled the Core log line `discounted txs:26, ops:85` against the `83` XDR operations and `83` `op_result_codes`:
- **Regular `ENVELOPE_TYPE_TX` envelopes (`24`):** `81` actual XDR operations (`TransactionFrame::getNumOperations()`, `src/transactions/TransactionFrame.cpp:242-247` → `81`).
- **Fee-bump `ENVELOPE_TYPE_TX_FEE_BUMP` envelopes (`2`, phase `0` component `0` indices `9` and `21`):** `1` inner operation each (`2` inner operations total). Per CAP-0015 fee/resource accounting, `FeeBumpTransactionFrame::getNumOperations()` (`src/transactions/FeeBumpTransactionFrame.cpp:643-646`) returns `mInnerTx->getNumOperations() + 1`, adding `1` wrapper accounting unit per fee-bump transaction (`2 + 2 = 4`).
- `ApplicableTxSetFrame::summary()` (`src/herder/TxSetFrame.cpp:2342-2391`, line `2365` & `2379`) sums `tx->getNumOperations()`, logging `81 + 4 = 85`.
- Actual XDR operations, LCM `tx_processing` operation results (`tx_processing[3]` `TxFeeBumpInnerSuccess`/`TxSuccess` with `1` op result; `tx_processing[24]` `TxFeeBumpInnerFailed`/`TxFailed` with `1` op result; `24` regular txs with `81` op results), and the `ops-1` projection (`internal/adapter/goingest/op_projection.go:168-185`) all count **`83`** actual operations. **No mismatch exists.**

### 11.4 Step 6: Three-Adapter Historical Parity (`lcm_50496895.xdr`)

- **Repository test:** `TestWorker_CompareOps1_HistoricalFixtureFromEnv` in [`cmd/workbench-worker/op_compare_test.go`](../../cmd/workbench-worker/op_compare_test.go) (`lines 260–314`), invoked with `WORKBENCH_HISTORICAL_LCM_PATH=.../lcm_50496895.xdr`.
- **Result:** Exit code **`0`**, test duration **`7.79s`** (package **`12.402s`**), `comparison_id=cmp_1cd7f258ef8ef657430e725f43be9d89`, **`3` adapters**, **`259` field comparisons**, **`0` discrepancies**, canonical `ops-1` `projection_sha256` = **`5b8c4a22712361c3f94897da5e030d72321a60f88791c8183a2de6df26a2a665`**.
- **Per-adapter execution results (verified via `workbench-worker compare --operation decode_ledger_operations --timeout-ms 60000 --json`, exit `0`, `comparison_id: cmp_1b1706d01dd69b9bea142746a29e41ac`, `status: "match"`, `259` field comparisons, `0` discrepancies):**

| Adapter ID | Adapter Version | SDK Version | Run State / Outcome | Execution / Decode | Canonical `ops-1` `projection_sha256` | `bundle_manifest_sha256` |
|---|---|---|---|---|---|---|
| `go-ingest` | `dev` | `v0.9.0` | `completed` / `pass` | `completed` / `success` | `5b8c4a22712361c3f94897da5e030d72321a60f88791c8183a2de6df26a2a665` | `9953fce2395109c42dea07993d1261f7664700276e2d3cdb735fdc560f355615` |
| `js-xdr` | `0.1.0` | `17.4.0` | `completed` / `pass` | `completed` / `success` | `5b8c4a22712361c3f94897da5e030d72321a60f88791c8183a2de6df26a2a665` | `e57dc4cfcf421a290fe71f4e127eab53c74ac617bc69b03c6f97723c8cb1240f` |
| `rust-xdr` | `0.1.0` | `30.0.0` | `completed` / `pass` | `completed` / `success` | `5b8c4a22712361c3f94897da5e030d72321a60f88791c8183a2de6df26a2a665` | `116c850dff37a56ce9a4354b9295327bc7145004529f00703ee70861e580ba55` |

- **Step 5 vs. Step 6 hash note:** The earlier Step 5 digest `a8679fa9248300c5f6787f5e11406b1d7ee8d3f5e3da7a3cd34b095903a6a902` (`9,479` B) was produced by an ad-hoc Python `json.dumps(..., sort_keys=True)` check over the JSON object, whereas **`5b8c4a22712361c3f94897da5e030d72321a60f88791c8183a2de6df26a2a665`** (`9,479` B) is the authoritative workbench `CanonicalOperationProjectionJSON` serialization (Go struct field order) and matches identically across all three adapters.

### 11.5 Closure Status, Green CI Verification & Preserved Owner Waivers

- **Preserved owner waivers & limitations (Section 10):** Authentic complete-`LedgerCloseMeta` `TransactionMetaV0` and `TransactionMetaV1` coverage remains waived (structurally unemitted by released Stellar Core versions; covered by synthetic tests), per-transaction `V0`/`V1` metadata testing remains deferred to a possible future phase, checkpoint-chain deviations remain documented in Section 11.1, and raw `lcm_50496895.xdr` remains stored externally (not committed to Git).
- **CI formatting fix & GitHub Actions gate (`e16e70fae162d3a5654a5d9969a9a87242fcfb80`):** Formatted `tools/inspect-ledger-features/main.go` (`gofmt -l .`, `git diff --check`, `go vet`, and `2/2` utility tests passed locally). GitHub Actions **`Core Engine CI` run `48647635048` (run #27)** completed with **`success`** across all 13 verification steps (JS adapter, Rust adapter, Go modules, Go formatting, `go vet`, build, unit/integration tests, and race-detector tests).
- **Unit 7 status:** **FORMALLY COMPLETE.**
- **Next authorized unit:** **Phase 9 Unit 8** (not started). Separate governance/release items **PR #2** (`OPEN`, `MERGEABLE`) and **PR #4** (`OPEN`, `MERGEABLE`) remain open and unmerged.
