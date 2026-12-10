# Phase 9 Unit 1: Historical Pubnet XDR Fixture Inventory & Direct Verification

This document records the reproducible retrieval, provenance, SHA-256 integrity, direct XDR feature inspection, three-SDK decoding verification, and six-dimensional evidence matrix for historical Stellar Public Network (`pubnet`) `LedgerCloseMeta` fixtures under ADR-003.

> **Storage & CI Policy:** Raw binary captures (`.xdr.zst` and extracted `.xdr`, ~`0.26 MiB`–`1.88 MiB` each) are intentionally **not** committed to Git, and ordinary GitHub Actions CI does not download Mainnet captures. Any contributor can reproduce the exact extracted bytes and verification outputs using the commands and repository tools below.

---

## 1. Source Provenance & Licensing

- **Registry:** AWS Open Data Registry — AWS Public Blockchain (`https://registry.opendata.aws/aws-public-blockchain/`)
- **License Reference:** `https://github.com/aws-samples/digital-assets-examples/blob/main/LICENSE` (MIT-0, permitting retrieval and redistribution; raw captures kept outside Git per repository policy)
- **Dataset / Network:** Stellar Public Network (`pubnet`), `v1.1/stellar/ledgers/pubnet`
- **Configuration URL:** `https://aws-public-blockchain.s3.amazonaws.com/v1.1/stellar/ledgers/pubnet/.config.json`
  - `networkPassphrase`: `"Public Global Stellar Network ; September 2015"`
  - `compression`: `"zstd"`, `ledgersPerBatch`: `1`, `batchesPerPartition`: `64000`
- **Archive Normalization Finding (Observed Directly):** Every ledger inspected in `aws-public-blockchain` `v1.1/stellar/ledgers/pubnet` from Protocol 12 (`29000000`) through Protocol 30 (`65695102`) carries `TransactionMetaV4` inside `tx_processing`, indicating the `v1.1` archive was exported/normalized with a Stellar Core v23+ exporter. Outer `LedgerCloseMeta` (`V0`/`V1`/`V2`), `TransactionEnvelope` (`TX_V0`/`TX`/`TX_FEE_BUMP`), `Preconditions`, `SignerKey`, and `OperationType` values remain preserved in their historical forms.

---

## 2. Historical Fixture Inventory & Integrity Records

For ledger `L`, `p_start = (L // 64000) * 64000`, `p_end = p_start + 63999`, `p_hex = f"{0xFFFFFFFF - p_start:08X}"`, `l_hex = f"{0xFFFFFFFF - L:08X}"`, and object URL is:
`https://aws-public-blockchain.s3.amazonaws.com/v1.1/stellar/ledgers/pubnet/{p_hex}--{p_start}-{p_end}/{l_hex}--{L}.xdr.zst`

| Ledger | Proto | Outer `LCM` | Compressed `.xdr.zst` (B / SHA-256) | Decompressed Batch `.xdr` (B / SHA-256) | Extracted `lcm_<seq>.xdr` (B / SHA-256) |
|---|---|---|---|---|---|
| `20000000` | `10` | `V0` | `9277` / `03cce9759b867a6328bdf4aca539ff4b1d7a19306e8f31a916e9471e9949fba0` | `48928` / `2558b7be5052993fb46f79a79543a47b6a94268d7716e5217a584c789a89079c` | `48916` / `1746cd104cc2bf58a0cff80d28adf7a67ba967314b59c8d27e0f0554e7d6baeb` |
| `25000000` | `11` | `V0` | `7146` / `ff381cda507779ad92f866c271b754b484709ca12a72ee73043150cee8127f23` | `38020` / `b25c590c4ea31ed6fefcdd5d925a200f3416eba16fbfa3963b4641dfb43a3dc8` | `38008` / `9ae0aecdde4f6cd5459284e7b2aca5aff5b9193a7c747693227345ebda7e1a35` |
| `29000000` | `12` | `V0` | `50131` / `a85dbf0ce496b9fbe6d76a6ad0e2dff448d5a9267a3b53788e8f36e46b23e956` | `305480` / `dc6cf73c77c05476c8c91063479061727ae722e71a059b2e239430b4fe3bb75f` | `305468` / `99de90037ffc935ab5a0fb7b7af06b95995645398955812f8488b5f213432eaf` |
| `30500000` | `13` | `V0` | `53973` / `fc58014483dbdb965466adee98ae21256cee597f14f59b0b3a9e2fb41754c6f4` | `266628` / `d42d4a9e847fb185664748860d49a41e8c34ebfeeddc91b03dcfdcfd3b5177b4` | `266616` / `d154288acbdf1538b7aeb59ef611e81451c9dacd4a9e45b4c175217b788989fc` |
| `38500001` | `18` | `V0` | `174215` / `6f970af34d590be77d7901c8fcee9e3f977fbc697cb4cec6e8c8938681e732b4` | `1042532` / `d6c01d53c472e57b7135650dd80e6661e69919283ee4a7f58db71b05855fca84` | `1042520` / `37d7a4c1d2926f28a4fc1f54bdc1ecf84bf444a5a55cc3658f2c01affd67623e` |
| `38500002` | `18` | `V0` | `191571` / `83399f43e7bc9e306a4ac346600ced52a44cc2d30a09a473d098b7fdacfd6a86` | `1043144` / `b58dfc0d97216854bec314f4f6690fbd115cc8342ededcf978ac993472b98388` | `1043132` / `b3b2fe218339b385f975e07472be9c6cd64565ad5294fdc8ce570ea1425e2c35` |
| `50500000` | `20` | `V1` | `185871` / `c2892c477271a6acfb1bd0e4c2d284e1426b181e12f7f96757665d81b352bff6` | `1015112` / `02c828f6d0bf5620d733995d0af15846acae98e446e9dfb9d3e29e971c5eac23` | `1015100` / `5dd79802068522169fc9200e6d1ac11550e63b82e19e5388e082c429fd8f5e5a` |
| `51500017` | `20` | `V1` | `140873` / `f2f141ee18af839a5e585cb6066a87c0bb2e06edaa57ece8acfb01752185233d` | `1198732` / `a9c033913d115f2af1dbefb7d5a305bcb181a329cde893744814603330c01c3b` | `1198720` / `c4ed69fca1ef82519ee40a161f0b9fd52c1443fda7e9328febe194ff16bc5c09` |
| `58500000` | `22` | `V1` | `198132` / `6dd096f333464b5d4f8e5a1b44a677fa3c59bb36edde74dc8e3f3f1b05fe5d0a` | `1878948` / `1c5346e194d544d34e54c1aee757a25f91a7520d84aa72379916381b411b16a1` | `1878936` / `97780f0da717fb0161b258b9193a8150bdbed65fde89817a30756af2a51d2a84` |
| `65695081` | `30` | `V2` | `151961` / `6e4ff3dd7efa75bb6874809a5b4416a85f958bc3fb9b77ca15bdb18183d62426` | `1795100` / `89564303bdf9533abb10b66b034889d4b45b7be838aab64bae2cb21e19a0c239` | `1795088` / `5e9ce6966671b833b253eea42bef52e5c2b2f805ca76792b91f0f6d3f8492b45` |
| `65695102` | `30` | `V2` | `175086` / `41db25fdc6dee9d255d5015db60ba9e7757abb5c090a04f0fe3544fd79b40fe5` | `1653788` / `2caa44f52f2343d3cc0cdda8d9e6468531abf6709b8f1f1ac036cbc80b75012c` | `1653776` / `0316872e732b0e341f69f92af0c589a1432309b6c4ef19860ee16423f738e9a3` |

---

## 3. Direct XDR Feature Inspection (`tools/inspect-ledger-features`)

Inspected directly from decoded `xdr.LedgerCloseMeta` structs using `go run ./tools/inspect-ledger-features --input <path>`:

| Ledger | Proto | Observed Features (`present`) | Observed `absent` / `pending` |
|---|---|---|---|
| `20000000` | `10` | `LedgerCloseMetaV0`, `TransactionSetV0`, `ENVELOPE_TYPE_TX_V0` (`25`), `25` `tx_processing`, `54` ops (`ChangeTrust`: `1`, `ManageSellOffer`: `41`, `Payment`: `3`, `SetOptions`: `9`), `TxSuccess` (`22`), `TxFailed` (`3`) | `TransactionMetaV0`/`V1` **absent** (archive has `TransactionMetaV4`: `25`); 3-way `ops-1` parity verified (`01cac381f47be55a63148674266d1dc934706fb7e44c173c35090ff344e026b0`) |
| `25000000` | `11` | `LedgerCloseMetaV0`, `TransactionSetV0`, `ENVELOPE_TYPE_TX_V0` (`14`), `14` `tx_processing`, `26` ops (`ManageSellOffer`: `21`, `Payment`: `4`, `SetOptions`: `1`), `TxSuccess` (`12`), `TxFailed` (`2`) | `TransactionMetaV0`/`V1` **absent** (archive has `TransactionMetaV4`: `14`); 3-way `ops-1` parity verified (`154eff0d639b620dc0fb2f3da5a5242921d213b2d0ce0d639bbec730a1e9e693`) |
| `29000000` | `12` | `LedgerCloseMetaV0`, `TransactionSetV0`, `ENVELOPE_TYPE_TX_V0` (`123`) | `TransactionMetaV0`/`V1` **absent** (archive has `TransactionMetaV4`: `123`) |
| `30500000` | `13` | `LedgerCloseMetaV0`, `TransactionSetV0`, `ENVELOPE_TYPE_TX` (`148`) | Fee-bump / `KEY_TYPE_MUXED_ED25519` absent in `30500000` (verified in `50500000`, `51500017`) |
| `38500001` | `18` | `LedgerCloseMetaV0`, `LIQUIDITY_POOL_WITHDRAW` (op `23`: `1`) | `TransactionMetaV0`–`V3` absent (`V4`: `420`) |
| `38500002` | `18` | `LedgerCloseMetaV0`, `LIQUIDITY_POOL_DEPOSIT` (op `22`: `1`) | `TransactionMetaV0`–`V3` absent (`V4`: `545`) |
| `50500000` | `20` | `LedgerCloseMetaV1`, `GeneralizedTransactionSetV1`, `TransactionPhase::V0` (`2`), `ENVELOPE_TYPE_TX_FEE_BUMP` (`12`), `InnerResultPair` (`12`), `PreconditionsV2` (`25`) | `TransactionMetaV3` **absent** (`V4`: `474`) |
| `51500017` | `20` | `LedgerCloseMetaV1`, `TransactionPhase::V0` (`2`), `KEY_TYPE_MUXED_ED25519`, `ENVELOPE_TYPE_TX_FEE_BUMP` (`2`), `InnerResultPair` (`2`), `PreconditionsV2` (`6`) | `TransactionMetaV3` absent (`V4`: `157`) |
| `58500000` | `22` | `LedgerCloseMetaV1`, `TransactionPhase::V0` (`2`), `INVOKE_HOST_FUNCTION` (op `24`: `113`), `ENVELOPE_TYPE_TX_FEE_BUMP` (`125`), `InnerResultPair` (`125`), `PreconditionsV2` (`130`) | Ops `25` (`EXTEND_FOOTPRINT_TTL`) & `26` (`RESTORE_FOOTPRINT`) absent (`pending` Pubnet fixture); `TransactionMetaV3` absent (`V4`: `353`) |
| `65695081` | `30` | `LedgerCloseMetaV2`, `ParallelTxsComponent` (`TransactionPhase::V1`: `1`, `V0`: `1`), `TransactionMetaV4` (`312`), `ED25519_SIGNED_PAYLOAD` (`2`), `ENVELOPE_TYPE_TX_FEE_BUMP` (`194`), `InnerResultPair` (`194`), `PreconditionsV2` (`20`), `INVOKE_HOST_FUNCTION` (`182`) | Ops `25`–`26` absent in `65695081` |
| `65695102` | `30` | `LedgerCloseMetaV2`, `ParallelTxsComponent` (`TransactionPhase::V1`: `1`, `V0`: `1`), `TransactionMetaV4` (`221`), `ENVELOPE_TYPE_TX_FEE_BUMP` (`109`), `InnerResultPair` (`109`), `PreconditionsV2` (`11`), `INVOKE_HOST_FUNCTION` (`105`) | Ops `25`–`26` absent in `65695102` |

---

## 4. Three-SDK Decoding Verification

Every extracted `lcm_<seq>.xdr` was decoded independently via Adapter Process Protocol v1 (`decode_ledger_meta`) by:
- **Go:** `go-ingest` (`github.com/stellar/go-stellar-sdk v0.9.0`)
- **JavaScript:** `js-xdr` (`@stellar/stellar-sdk@17.4.0` on Node.js `24.21.0`)
- **Rust:** `rust-xdr` (`stellar-xdr = "=30.0.0"`)

| Ledger | Input Bytes | `go-ingest` | `js-xdr` | `rust-xdr` | Outer Variant | Canonical `LedgerSemanticProjection` v1 SHA-256 (All 3 Match) |
|---|---|---|---|---|---|---|
| `29000000` | `305468` | `success` | `success` | `success` | `0` (`V0`) | `7d5da567344b729c890c7dde2877d327c9c9dd7e2cd4e7b5fa51bf8ada93ce1c` |
| `30500000` | `266616` | `success` | `success` | `success` | `0` (`V0`) | `49fbe252a4087fa59de8519970653bb25c47b897dd8636f4de4ff3cd5e2d596a` |
| `38500001` | `1042520` | `success` | `success` | `success` | `0` (`V0`) | `bd5386820b0eb5aed39d1b4154072b3bbbdbfaa051c427c6349152ba00c468d1` |
| `38500002` | `1043132` | `success` | `success` | `success` | `0` (`V0`) | `6f21bdd3804cbc089ca0d2ab4898838b8ab9fbf8880500fb61eb03caefd1c528` |
| `50500000` | `1015100` | `success` | `success` | `success` | `1` (`V1`) | `8f2c940ff6444a27d87c4e8466656cf66489497f1e6c719c3f5adc2d1be475a4` |
| `51500017` | `1198720` | `success` | `success` | `success` | `1` (`V1`) | `03171fac4249b853281e7b43349f27b87822769a1705e054039ddbb20db972f9` |
| `58500000` | `1878936` | `success` | `success` | `success` | `1` (`V1`) | `7d4cff83390d6d58741d9e098a5ec6d3363f01e086734e68adfbe7eef846cec1` |
| `65695081` | `1795088` | `success` | `success` | `success` | `2` (`V2`) | `ef7c319636b3b45ab44a7ff23cbd68c6a67c29222c461bc410649fcdf173207b` |
| `65695102` | `1653776` | `success` | `success` | `success` | `2` (`V2`) | `ff238af52d50b2a816382ef7f1e09565b9afee306027aa576a5e3092e3582111` |

---

## 5. Six-Dimensional Evidence Matrix

| Transition / Feature | Representative Ledger(s) | 1. Protocol Spec | 2. SDK Types | 3. Sample Retrieval | 4. Direct XDR Feature Presence | 5. 3-SDK Decode | 6. Provenance & License |
|---|---|---|---|---|---|---|---|
| Pre-P13 (`LedgerCloseMetaV0`, `ENVELOPE_TYPE_TX_V0`) | `29000000` | `verified` | `verified` | `verified` | `verified` (`V0`, `TX_V0`; `TransactionMetaV0`/`V1` **absent** in `v1.1` archive) | `verified` | `verified` |
| Protocol 13 (`ENVELOPE_TYPE_TX`, `ENVELOPE_TYPE_TX_FEE_BUMP`, `InnerResultPair`, `KEY_TYPE_MUXED_ED25519`) | `30500000`, `50500000`, `51500017` | `verified` | `verified` | `verified` | `verified` (`TX` in `30500000`, fee-bump + `InnerResultPair` in `50500000`, `MUXED_ED25519` in `51500017`) | `verified` | `verified` |
| Protocol 18 (`LIQUIDITY_POOL_DEPOSIT` 22, `LIQUIDITY_POOL_WITHDRAW` 23) | `38500001`, `38500002` | `verified` | `verified` | `verified` | `verified` (op `23` in `38500001`, op `22` in `38500002`) | `verified` | `verified` |
| Protocol 19 (`PreconditionsV2`, `ED25519_SIGNED_PAYLOAD`) | `50500000`, `65695081` | `verified` | `verified` | `verified` | `verified` (`PreconditionsV2` in `50500000`, `ED25519_SIGNED_PAYLOAD` in `65695081`) | `verified` | `verified` |
| Protocol 20 (`LedgerCloseMetaV1`, `TransactionMetaV3`, ops `24`–`26`) | `50500000`, `58500000` | `verified` | `verified` | `verified` | `pending` (`LedgerCloseMetaV1` & op `24` `verified`; `TransactionMetaV3` absent in `v1.1` archive; ops `25`–`26` `pending`) | `verified` | `verified` |
| Protocol 23+ (`LedgerCloseMetaV2`, `ParallelTxsComponent` / `TransactionPhase::V1`, `TransactionMetaV4`) | `65695081`, `65695102` | `verified` | `verified` | `verified` | `verified` (`V2`, `Phase::V1`, `TransactionMetaV4` directly observed in both) | `verified` | `verified` |

---

## 6. Reproducible Retrieval & Verification Commands

All downloads enforce a `32 MiB` read bound, write into an isolated directory without executing extracted files, reject symlinks in `tools/inspect-ledger-features`, and refuse overwriting existing outputs (`O_EXCL` `0400`) in `tools/extract-ledger-meta`. (These user-space checks do not constitute an OS-level memory sandbox.)

```bash
# Example for ledger L=38500001 (replace L and URL hex prefixes per Section 2):
WORKDIR=$(mktemp -d)
curl -fsSL --max-filesize 33554432 -o "$WORKDIR/38500001.xdr.zst" \
  https://aws-public-blockchain.s3.amazonaws.com/v1.1/stellar/ledgers/pubnet/FDB40BFF--38464000-38527999/FDB37F9E--38500001.xdr.zst
zstd -d -f "$WORKDIR/38500001.xdr.zst" -o "$WORKDIR/38500001.xdr"
go run ./tools/extract-ledger-meta --input "$WORKDIR/38500001.xdr" --ledger 38500001 --output "$WORKDIR/lcm_38500001.xdr"
go run ./tools/inspect-ledger-features --input "$WORKDIR/lcm_38500001.xdr"
```

---

## 7. Phase 9 Unit 7: Authentic Historical `ops-1` Three-Adapter Parity & Remaining Gaps

### Qualifying Historical Fixtures (`ops-1` Bounds: `tx_processing <= 32`, `ops <= 200`, `<= 24 KiB`)

Retrieved from AWS Public Blockchain (`s3://aws-public-blockchain/v1.1/stellar/ledgers/pubnet`, MIT-0) and verified directly via `tools/extract-ledger-meta`, `tools/inspect-ledger-features`, all three pinned adapters (`decode_ledger_operations`), and `TestWorker_CompareOps1_HistoricalFixtureFromEnv`:

| Ledger | Proto | Outer `LCM` | `tx_set` / `tx_processing` | Total Ops | `.xdr.zst` (B / SHA-256) | Extracted `lcm_<seq>.xdr` (B / SHA-256) | Canonical `ops-1` JSON (B / SHA-256, All 3 Match) | Worker `ComparisonReportV2` |
|---|---|---|---|---|---|---|---|---|
| `20000000` | `10` | `V0` | `25` / `25` | `54` (`CHANGE_TRUST`: 1, `MANAGE_SELL_OFFER`: 41, `PAYMENT`: 3, `SET_OPTIONS`: 9; `txSUCCESS`: 22, `txFAILED`: 3) | `9277` / `03cce9759b867a6328bdf4aca539ff4b1d7a19306e8f31a916e9471e9949fba0` | `48916` / `1746cd104cc2bf58a0cff80d28adf7a67ba967314b59c8d27e0f0554e7d6baeb` | `7948` / `de79298c7cd1a92be418ef9ca26ae5deb1123abc88dcaf5e322dd52f4d08fb46` | `match` (`0` diffs, `221` field comparisons, `projection_sha256: 01cac381f47be55a63148674266d1dc934706fb7e44c173c35090ff344e026b0`) |
| `25000000` | `11` | `V0` | `14` / `14` | `26` (`MANAGE_SELL_OFFER`: 21, `PAYMENT`: 4, `SET_OPTIONS`: 1; `txSUCCESS`: 12, `txFAILED`: 2) | `7146` / `ff381cda507779ad92f866c271b754b484709ca12a72ee73043150cee8127f23` | `38008` / `9ae0aecdde4f6cd5459284e7b2aca5aff5b9193a7c747693227345ebda7e1a35` | `4519` / `7d2a494f956960c8127f08466d42c526062030a833fceae59676b5111adfe387` | `match` (`0` diffs, `126` field comparisons, `projection_sha256: 154eff0d639b620dc0fb2f3da5a5242921d213b2d0ce0d639bbec730a1e9e693`) |

### Qualifying Historical Testnet Fixtures (`Test SDF Network ; September 2015`, **not Pubnet**)

Retrieved and independently reproduced (`2026-12-03`) from the public Testnet Galexie data lake (`aws-public-blockchain`, `v1.1/stellar/ledgers/testnet/2025-12-18/`) and Testnet RPC `getLedgers` (`https://soroban-testnet.stellar.org`), verified via `tools/inspect-ledger-features`, direct `go-stellar-sdk` XDR inspection, and `TestWorker_CompareOps1_HistoricalFixtureFromEnv` across all three production adapters (`go-ingest`, `js-xdr`, `rust-xdr`):

| Ledger | Network & Source | Proto | Outer `LCM` | `tx_set` / `tx_processing` | Total Ops | Raw / Extracted `.xdr` (B / SHA-256) | Verified Target Operation & Result | Worker `ComparisonReportV2` |
|---|---|---|---|---|---|---|---|---|
| `5818357` | **Testnet** (`v1.1/stellar/ledgers/testnet/2025-12-18/FFA81BFF--5760000-5823999/FFA7380A--5818357.xdr.zst`) | `30` | `V2` | `20` / `20` | `20` (`CreateAccount`: 3, `ExtendFootprintTtl`: 2, `InvokeHostFunction`: 11, `ManageData`: 1, `Payment`: 3) | `.xdr.zst`: `25241` / `26108d1316028d42b42963f61bcfcb22f7ba8f35264e738b2ef6c332f037439f`<br>`lcm_5818357.xdr`: `350076` / `beb49ed5c832db9afbf58daef37f50f7d1691a99bb9cc6cfc966913a99ddfa09` | **Op `25` (`EXTEND_FOOTPRINT_TTL`):** `tx_index=7` (`5f20f76980a2ba2b99045ef946a118f64cc3e84f58d19a1bfec65b4109e0cd59`, `extend_to=1036800`) and `tx_index=16` (`63d700d45dfc81e80dce2b666e5bf0f24f9b114e483f29f7fdabc7c141318972`, `extend_to=130958`), both `txSUCCESS` / `ExtendFootprintTtlSuccess`; `TransactionMetaV4`: `20`; header hash `b9fdbef4ddcb50ebd91566885027613f17c1f5ceb5af739b73fabdf28634662d` | `match` (`0` diffs, `158` field comparisons, `projection_sha256: 857267a2c416313b777adbf6d76b948c437c016d6a551ad2d513fae25b3d72fb`) |
| `6059628` | **Testnet** (`https://soroban-testnet.stellar.org` `getLedgers` `startLedger=6059628`) | `30` | `V2` | `23` / `23` | `22` (`ChangeTrust`: 1, `CreateAccount`: 2, `InvokeHostFunction`: 17, `ManageData`: 1, `Payment`: 1, `RestoreFootprint`: 1) | `lcm_6059628.xdr`: `203264` / `6f240a6d9bdb35e1d06f7da46a7843bc9b0763bc939ff7a74ca7f2c100841c9f` | **Op `26` (`RESTORE_FOOTPRINT`):** `tx_index=17` (`76813c13c087ac3f8a95278da16301fc3bf2d9d429251064dae0fb5b6cf22720`), `txSUCCESS` / `RestoreFootprintSuccess`; `TransactionMetaV4`: `23`; header hash `421f0bc85b6ae2c1a26dc6d28063641b98e098ba1d50b94209afc3e8e5090f3f` | `match` (`0` diffs, `180` field comparisons, `projection_sha256: 661badec5df4aa405655530d90430de2fbdd2b2ca49fd3a6db9048eb214f753f`) |

> [!NOTE]
> `5818357` and `6059628` are authentic **Testnet** network captures, not Pubnet captures. Per `LedgerWitness/ledgerwitness` (`docs/spec/normalization.md`), an alternate RPC capture of `5818357` (`ledger.rpc.xdr`, SHA-256 `a64ad0d2e957447bf31ddf728b0432a4480a7dff72f33b569876605c6ed2f322`) differs from the Galexie data-lake copy only in `ext` v0 vs v1, operation change ordering, and `core_metrics`/`invoke_time_nsecs` timing diagnostics.

### Qualifying Historical Pubnet `TransactionMetaV3` Fixture (SCP-Anchored Stellar Core `30.0.0` Non-Backfill Replay)

Retrieved (`2026-12-10`) via bounded `stellar-core catchup 50496895/1` (`30.0.0`, source commit `0e49751aa9ddf892302cca02cea7f3f5d97df9f1`) with `--trusted-hash 3bd69b0d3584f89f1fbc2b676ef7f771ac3e07f610f2206af23ea26bcca44682` (established by 13 continuous SCP-anchored `verify-checkpoints` segments from live SCP ledger `65890239` down to `50496895`; see [`docs/validation/unit7-scope-decision.md`](unit7-scope-decision.md) Section 11 for audit and deviation details) and explicit non-backfill TOML (`EMIT_CLASSIC_EVENTS=false`, `BACKFILL_STELLAR_ASSET_EVENTS=false`, `BACKFILL_RESTORE_META=false`), verified via `tools/inspect-ledger-features`, direct `go-stellar-sdk` XDR inspection, and `TestWorker_CompareOps1_HistoricalFixtureFromEnv`:

| Ledger | Network & Source | Proto | Outer `LCM` | Nested `TransactionMeta` | `tx_set` / `tx_processing` | Total Ops / Results | Raw `lcm_50496895.xdr` (B / SHA-256) | Canonical `ops-1` JSON (B / SHA-256, All 3 Match) | Worker `ComparisonReportV2` |
|---|---|---|---|---|---|---|---|---|---|
| `50496895` | **Pubnet** (`Public Global Stellar Network ; September 2015`; SDF archive `core_live_001`–`003`, `transactions-0302857f.xdr.gz` `1,602,201` B SHA-256 `d3e5f52713a4f8efc14264db74b8c804003da00d213c84b91bd3ca77ab57d99f`, `ledger-0302857f.xdr.gz` `15,020` B SHA-256 `18397ab48a05f95cbc942d2d8969a693dca4442c3188723f422824465bbb7ddf`, Core `30.0.0` `--trusted-hash` replay) | `20` | `V1` | **`TransactionMetaV3`: `26`** (`100%`, zero `V4`) | `26` (`24` `TX`, `2` `FEE_BUMP`) / `26` (`16` `TxSuccess`, `8` `TxFailed`, `1` `TxFeeBumpInnerSuccess`, `1` `TxFeeBumpInnerFailed`) | **`83`** (`CHANGE_TRUST`: 1, `CLAIM_CLAIMABLE_BALANCE`: 1, `MANAGE_BUY_OFFER`: 35, `MANAGE_SELL_OFFER`: 36, `PATH_PAYMENT_STRICT_RECEIVE`: 4, `PATH_PAYMENT_STRICT_SEND`: 4, `PAYMENT`: 2; Core log `ops:85` adds `+1` per fee-bump wrapper per CAP-0015) | `113488` / `cfa5e4011fcfc62b17be8e49053d2ea9aed68f258d1866a8daf2e12cf9a6957f` (header hash `3bd69b0d3584f89f1fbc2b676ef7f771ac3e07f610f2206af23ea26bcca44682`) | `9479` / `5b8c4a22712361c3f94897da5e030d72321a60f88791c8183a2de6df26a2a665` | `match` (`0` diffs, `259` field comparisons across `go-ingest` `v0.9.0`, `js-xdr` `17.4.0`, `rust-xdr` `30.0.0`) |

> [!NOTE]
> **External storage:** Consistent with repository policy, `lcm_50496895.xdr` (`113,488` bytes) is **not committed to Git**; the raw capture and replay artifacts are preserved externally in the operator's persistent local scratch directory (`.../scratch/unit7_v3_replay_50496895/lcm_50496895.xdr`).

### Retrieval Route & Coverage Gap Status (Unit 7 Technical Verification Complete)
- **Protocol 20 `LedgerCloseMetaV1` & Authentic `TransactionMetaV3`:** **Satisfied on Pubnet** (`50496895`, `26` `TransactionMetaV3`, `26` `tx_processing`, `83` ops/results, `9,479` B canonical `ops-1` JSON, `259` field comparisons, `0` discrepancies across all three adapters).
- **Operation `25` (`EXTEND_FOOTPRINT_TTL`), Operation `26` (`RESTORE_FOOTPRINT`), & Protocol 20+ `LedgerCloseMetaV2`:** Satisfied on authentic **Testnet** network captures (`5818357` and `6059628`), both within `ops-1` bounds (`tx_processing <= 32`, `ops <= 200`, `<= 24 KiB`). Pubnet-only captures of Ops `25`/`26` within `ops-1` bounds remain unretrieved without billing-enabled Hubble BigQuery.
- **Hubble BigQuery (`crypto-stellar.crypto_stellar`):** `bq` / `gcloud` CLI tools are not installed in this environment, so BigQuery queries A and B were not executed locally.
- **AWS `v1.0/stellar/` & Testnet `v1.1` Partitions:** `v1.0/stellar/` has `0` keys; `v1.1/stellar/ledgers/testnet/2025-06-18/` (`703999`: Proto `23`, `0` txs) and `2025-08-14/` (`2156494`: Proto `24`, `TransactionMetaV4`) and `2025-12-18/` (`5818357`: Proto `30`, `TransactionMetaV4`) do not provide pre-`V4` `TransactionMeta`.
- **`TransactionMeta` `V0` and `V1` (Owner-Approved Waiver):** Authentic complete-`LedgerCloseMeta` `TransactionMetaV0` and `TransactionMetaV1` coverage is **waived by explicit owner decision** (`2026-12-09`) because no released Stellar Core version emitted complete `LedgerCloseMeta` containing `V0` or `V1` (`v12.2.0` moved to `V2` before `v12.3.0` introduced `LedgerCloseMeta`). Synthetic `V0`/`V1` unit/conformance coverage remains in place, and any per-transaction `tx_meta` track is deferred to a possible future phase.
