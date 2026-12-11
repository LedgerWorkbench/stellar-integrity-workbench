# ADR-003: Historical Protocol Regression and Operation-Level Conformance

## 1. Title
Historical Protocol Regression Corpus and Bounded Operation-Level Cross-SDK Conformance

## 2. Status
**Accepted; Phase 9 implementation Units 0–8 integrated into `main` (2026-12-10); evidence matrix reconciled (2026-12-11, Issue #16).** ADR-003 was accepted before Phase 9 implementation began; [PR #2](https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/2) (introducing ADR-003) was merged into `main` at `819f596b5af23253417b931457ae2efd18e2c165`, and [PR #4](https://github.com/LedgerWorkbench/stellar-integrity-workbench/pull/4) (Phase 9 implementation Units 0–8) was merged into `main` at `ccbd60eb91f2f70017a5044b2f464e08455bef43`. Original design-time decisions and rationale are preserved below alongside clearly labeled as-built reconciliation notes.

## 3. Date
2026-12-02

## 4. Context and Problem Statement
Phase 8 (`39cb8a36f45d53ee0ee7140e479a688a4ed7c0b2` on `main`) established three independent Stellar XDR adapters — `go-ingest` (`github.com/stellar/go-stellar-sdk v0.9.0`), `js-xdr` (`@stellar/stellar-sdk@17.4.0` on Node.js `24.21.0`), and `rust-xdr` (`stellar-xdr = "=30.0.0"` on `rustc 1.97.1`) — all emitting `LedgerSemanticProjection` v1 under Adapter Process Protocol v1 and verified via multi-way comparison (`schemas/comparison-report-v2.schema.json`, `2.0.0`).

Currently, `LedgerSemanticProjection` v1 only projects ledger-header metadata (`sequence`, `protocol_version`, `close_time_unix`, `ledger_hash`, `previous_ledger_hash`) and transaction-level summary counts/hashes (`total`, `successful`, `failed`, ordered `hashes` capped at `256`, `hashes_truncated`). It does not inspect operations, operation results, `TransactionMeta` variants, or historical protocol transitions across earlier `LedgerCloseMeta` eras.

Three independent SDKs can agree completely on ledger headers and transaction hashes while exhibiting **projected-field disagreements** on:
1. Operation types, `MuxedAccount` usage, or envelope variant structures inside `TransactionEnvelope`s.
2. Per-operation `OperationResult` codes inside `tx_processing` (including `txFeeBumpInnerSuccess` / `txFeeBumpInnerFailed` inner results).
3. `TransactionMeta` union arms (`V0`..`V4`) and operation metadata counts.
4. Historical `LedgerCloseMeta` structures from earlier Stellar protocol versions.

At the same time, Adapter Process Protocol v1 (`schemas/adapter-request.schema.json`) intentionally does **not** supply a `network_passphrase`, which prevents computing `TransactionEnvelope` hashes to correlate `tx_set` envelopes with `tx_processing` entries when their ordering differs. Phase 9 must therefore define a bounded operation-level scope computable directly from `LedgerCloseMeta` without introducing `network_passphrase` into the existing request schema.

## 5. Goals
- Extend cross-SDK conformance to a bounded, deterministic operation-level summary projection computable directly from `LedgerCloseMeta` without `network_passphrase`.
- Establish a verified, reproducible historical protocol regression corpus spanning key Stellar protocol transitions (V0, V1, V2; classic, fee-bump, AMM, preconditions, Soroban, and parallel execution).
- Freeze `LedgerSemanticProjection` v1 (`projection_version: "1"`) and preserve all Phase 6/7/8 evidence bundles and v1.0.0/v2.0.0 comparison reports unchanged and verifiable.
- Preserve independent adapter implementation across Go, JavaScript, and Rust with zero shared decoding logic.
- Classify outer unknown discriminants, SDK decode failures (including unknown inner discriminants, SDK resource-limit rejections, and post-decode structural inconsistencies), and any future valid SDK-recognized out-of-scope variants deterministically with explicit sequential classification stages.

## 6. Non-Goals
- **No `network_passphrase` / envelope-hash correlation:** Matching individual `tx_set` envelopes to `tx_processing` results by transaction hash is out of scope without a separately approved architectural decision for Protocol v2.
- **No claim of complete operation-level semantic parity:** Bounded summary parity does not prove full operation-body, `MuxedAccount` value, or `TransactionMeta` tree equivalence.
- **No full operation-body or ledger-entry-change projection:** Arbitrary Soroban host-function arguments, `LedgerEntryChange` blobs, and `SCVal` trees are excluded.
- **No SCP consensus replay, Horizon/RPC indexing, or committing multi-megabyte binary XDR captures to Git.**
- **No replacement of `ProcessRunner`'s subprocess isolation model.**

## 7. Existing Architectural Constraints
- **Worker (`cmd/workbench-worker`):** Validates corpus manifests (`reportsafety.ValidateJSON` + `corpus.ValidateManifestBytes`), verifies local XDR inputs (`localfile.Store` with `os.Root`), runs allowlisted adapters via `ProcessRunner`, evaluates assertions (`internal/assertion`), writes immutable `O_EXCL` `0400` bundles (`internal/evidence`), and compares projections (`CompareProjectionsMulti`, `WriteComparisonReportV2`).
- **Protocol v1 (`schemas/adapter-request.schema.json`, `schemas/adapter-result.schema.json`):** At Phase 8 baseline, restricted `operation` to `["decode_ledger_meta"]` and `input_format` to `["LedgerCloseMeta"]`, with `semantic_projection` typed as `["object", "null"]`, without `network_passphrase`. *(As-built in Phase 9 Unit 2: `operation` extended to `["decode_ledger_meta", "decode_ledger_operations"]`, keeping `decode_ledger_meta` as default and preserving the passphrase-free boundary.)*
- **Projection v1 (`internal/adapter/projection.go`):** Enforces `DisallowUnknownFields()` and `projection_version == "1"`.
- **Evidence & Report Verifiers:** `VerifyBundle` checks `manifest.json` schema and artifact SHA-256 digests; `VerifyComparisonReport` dispatches on `schema_version` (`1.0.0` vs `2.0.0`).

## 8. Relevant Historical Protocol Transitions and Evidence Matrix

### 8.1 Six-Dimension Historical Evidence Matrix
Protocol version alone does **not** prove a particular XDR structure was emitted (for example, CAP-0067 `TransactionMetaV4` emission is configuration-dependent). Each row below separates:
1. **Protocol Spec Support**
2. **SDK Type / Decoder Availability** (pinned `go-stellar-sdk v0.9.0`, `@stellar/stellar-sdk@17.4.0`, `stellar-xdr = "=30.0.0"`)
3. **Sample Retrieval**
4. **Direct Feature Presence in XDR**
5. **3-SDK Decode Evidence**
6. **Provenance, Integrity & Licensing**

| Transition / Sample | Targeted XDR Feature(s) | 1. Protocol Spec | 2. SDK Types | 3. Sample Retrieval | 4. Direct Feature Presence | 5. 3-SDK Decode | 6. Provenance & License |
|---|---|---|---|---|---|---|---|
| Pre-P13 Classic (`LedgerCloseMetaV0` — Pubnet `20000000` [P10], `25000000` [P11], `29000000` [P12]) | Outer `LedgerCloseMetaV0`, `ENVELOPE_TYPE_TX_V0`, nested `TransactionMetaV0`/`V1` | `verified` (Stellar XDR) | `verified` (Go/JS/Rust) | `verified` (Pubnet AWS `v1.1`, external to Git) | `verified` for `LedgerCloseMetaV0`, `TransactionSetV0`, `ENVELOPE_TYPE_TX_V0`; nested `TransactionMetaV0`/`V1` **absent** in AWS `v1.1` (`V4`-normalized) and **waived** by owner decision (`2026-12-09`; synthetic `V0`/`V1` tests retained, per-tx `tx_meta` deferred) | `verified` (`v1` on `29000000`; 3-way `ops-1` parity, `0` diffs on Pubnet `20000000` & `25000000`, agent-reported in Unit 7) | `verified` (`docs/validation/historical-fixture-inventory.md`, MIT-0 archive; raw captures external) |
| Protocol 13 (CAP-0015, CAP-0019, CAP-0027 — Pubnet `30500000` [P13], `50500000` & `51500017` [P20], `50496895` [P20]) | `ENVELOPE_TYPE_TX`, `ENVELOPE_TYPE_TX_FEE_BUMP`, `InnerResultPair`, `KEY_TYPE_MUXED_ED25519` | `verified` ([Protocol 13](https://developers.stellar.org/docs/learn/encyclopedia/network-configuration/protocol-13)) | `verified` (Go/JS/Rust) | `verified` (Pubnet AWS `v1.1` & SDF archive, external to Git) | `verified` (`TX` in `30500000`; fee-bump + `InnerResultPair` in `50500000`, `51500017`, `50496895`; `KEY_TYPE_MUXED_ED25519` in `51500017`) | `verified` (`v1` on `30500000`, `50500000`, `51500017`; 3-way `ops-1` parity incl. fee-bump `InnerResultPair` on Pubnet `50496895`) | `verified` (`docs/validation/historical-fixture-inventory.md`; raw captures external) |
| Protocol 18 (CAP-0038 AMMs — Pubnet `38500001`, `38500002`) | `LIQUIDITY_POOL_DEPOSIT` (22), `LIQUIDITY_POOL_WITHDRAW` (23) | `verified` ([CAP-0038](https://github.com/stellar/stellar-protocol/blob/master/core/cap-0038.md)) | `verified` (Go/JS/Rust) | `verified` (Pubnet AWS `v1.1`, external to Git) | `verified` (op `23` in `38500001`, op `22` in `38500002`; nested `TransactionMetaV4` from archive normalization) | `verified` (`v1` 3-SDK decode on both; both exceed `ops-1` 32-tx ceiling; ops `22`–`23` covered in `ops-1` unit/conformance tests) | `verified` (`docs/validation/historical-fixture-inventory.md`; raw captures external) |
| Protocol 19 (CAP-0021, CAP-0040 — Pubnet `50500000` [P20], `65695081` [P30]) | `PreconditionsV2`, `ED25519_SIGNED_PAYLOAD` | `verified` ([CAP-0021](https://github.com/stellar/stellar-protocol/blob/master/core/cap-0021.md)) | `verified` (Go/JS/Rust) | `verified` (Pubnet AWS `v1.1`, external to Git) | `verified` (`PreconditionsV2` in `50500000` & `65695081`; `ED25519_SIGNED_PAYLOAD` in `65695081`) | `verified` (`v1` 3-SDK decode on both) | `verified` (`docs/validation/historical-fixture-inventory.md`; raw captures external) |
| Protocol 20 (CAP-0046 Soroban — **Pubnet** `50496895` [P20], `50500000` [P20], `58500000` [P22]) | Outer `LedgerCloseMetaV1`, nested `TransactionMetaV3`, op `24` (`INVOKE_HOST_FUNCTION`) | `verified` ([Protocol 20](https://developers.stellar.org/docs/learn/encyclopedia/network-configuration/protocol-20)) | `verified` (Go/JS/Rust) | `verified` (Pubnet `50496895` via SCP-anchored Core `30.0.0` non-backfill replay; `50500000`/`58500000` via AWS `v1.1`; external to Git) | `verified` (`LedgerCloseMetaV1` + `26/26` nested `TransactionMetaV3` in `50496895`; op `24` in `58500000`) | `verified` (3-way `ops-1` parity on Pubnet `50496895`: `26` txs, `83` ops, `259` comparisons, `0` diffs; `v1` on `50500000` & `58500000`) | `verified` (`docs/validation/historical-fixture-inventory.md`, `docs/validation/unit7-scope-decision.md` Section 11 noting operator-reported SCP checkpoint chain and temp-artifact loss) |
| Operations `25`–`26` (**Testnet**, *distinct from Pubnet* — `5818357` & `6059628` [P30]) | `EXTEND_FOOTPRINT_TTL` (25), `RESTORE_FOOTPRINT` (26), outer `LedgerCloseMetaV2`, nested `TransactionMetaV4` | `verified` ([Protocol 20](https://developers.stellar.org/docs/learn/encyclopedia/network-configuration/protocol-20)) | `verified` (Go/JS/Rust) | `verified` (**Testnet** AWS `v1.1` `5818357` & Testnet RPC `6059628`, external to Git; Pubnet `<= 32`-tx captures unretrieved without billing-enabled Hubble) | `verified` (**Testnet** `5818357`: Op `25` x2, `V2`/`TransactionMetaV4`; `6059628`: Op `26` x1, `V2`/`TransactionMetaV4`) | `verified` (3-way `ops-1` parity, `0` diffs on both Testnet fixtures, independently reproduced `2026-12-03`) | `verified` (`docs/validation/historical-fixture-inventory.md`, `docs/validation/unit7-scope-decision.md`; raw captures external) |
| Protocol 23+ (`LedgerCloseMetaV2` — Pubnet `65695081` & `65695102`, Protocol `30`) | Outer `LedgerCloseMetaV2`, `ParallelTxsComponent` (`TransactionPhase::V1`), nested `TransactionMetaV4` | `verified` ([Protocol 23](https://stellar.org/blog/developers/stellar-protocol-23-whisk), Protocol 30) | `verified` (Go/JS/Rust) | `verified` (Pubnet AWS `v1.1`, `65695102`: `1,653,776` B, `031687...`, external to Git) | `verified` directly via `tools/inspect-ledger-features` (`LedgerCloseMetaV2`, `TransactionPhase::V1` [`1`], `TransactionMetaV4` [`221` in `65695102`, `312` in `65695081`]) | `verified` (`v1` 3-way parity on `65695102` [`cmp_28486388ead51cf5422aa0d364a0e9a7`, `233/233` match] & `65695081`; both exceed `ops-1` 32-tx ceiling; `ops-1` on `V2`/`TransactionMetaV4` verified on Testnet `5818357` & `6059628`) | `verified` (`docs/validation/ledger-sample-65695102.md`, `docs/validation/historical-fixture-inventory.md`; raw captures external) |

**Clarification on Ledger `65695102` (Design-Time Principle & Post-Inspection Update):** Protocol version alone never proves that `ParallelTxsComponent` or `TransactionMetaV4` is present without direct XDR inspection. At ADR-003 drafting time, Ledger `65695102` (Protocol 30) had been verified for 3-SDK `LedgerSemanticProjection` v1 parity (`cmp_28486388ead51cf5422aa0d364a0e9a7`, 233/233 fields match) but had not yet been directly inspected for nested features. Subsequent Phase 9 Unit 1 inspection via `tools/inspect-ledger-features` directly confirmed `LedgerCloseMetaV2`, `ParallelTxsComponent` (`TransactionPhase::V1`), and `TransactionMetaV4` (`221` entries) in `65695102` (and `312` in `65695081`). Because both Pubnet captures exceed the calibrated `ops-1` `32`-transaction ceiling, `ops-1` parity for `LedgerCloseMetaV2` + `TransactionMetaV4` was verified on qualifying Testnet Protocol `30` captures (`5818357` and `6059628`).

### 8.2 Passphrase-Free Data Boundary
Inspection of `LedgerCloseMeta` in `go-stellar-sdk v0.9.0` and `stellar-xdr = "=30.0.0"` confirms two distinct, passphrase-free views:
1. **`tx_processing` (application order):** `TransactionHash`, `TransactionResult` (containing `OperationResult[]` for `txSuccess`/`txFailed` and `InnerResultPair` for fee-bump transactions), and `txApplyProcessing` (`TransactionMeta` V0..V4).
2. **`tx_set` (envelope structure):** `TransactionSet` (V0) and `GeneralizedTransactionSet` (V1/V2) holding `TransactionEnvelope`s (`ENVELOPE_TYPE_TX_V0`, `ENVELOPE_TYPE_TX`, `ENVELOPE_TYPE_TX_FEE_BUMP`), `operations[]` (`OperationType` 0..26, `sourceAccount` `MuxedAccount` discriminant).

Without `network_passphrase`, `tx_set` envelopes cannot be hash-matched to `tx_processing` results. Therefore, operation-level projection keeps `tx_processing` summaries and `tx_set` structural summaries separate.

## 9. Options Considered

1. **Option 1: Mutate `LedgerSemanticProjection` v1 in place.**
   - *Rejected:* Breaks `DisallowUnknownFields()`, invalidates all Phase 7/8 `CanonicalProjectionHash` digests, and breaks v1 bundle/report reproducibility.
2. **Option 2: Replace v1 with a single monolithic `LedgerSemanticProjection` v2.**
   - *Rejected:* Forces all existing ledger-only assertions and workflows to migrate simultaneously and couples header regressions to operation-level schema churn.
3. **Option 3 (Recommended): Freeze `LedgerSemanticProjection` v1 and add an opt-in `decode_ledger_operations` operation emitting `OperationSemanticProjection` (`projection_version: "ops-1"`).**
   - *Accepted design:* Existing `decode_ledger_meta` + `LedgerSemanticProjection` v1 remains 100% unchanged; operation-level runs and comparisons opt into `decode_ledger_operations`.

## 10. Decision and Rationale
Adopt **Option 3** with **Bounded Operation & Result Summary Scope (`Option D`)**:
- Extend `schemas/adapter-request.schema.json` `operation` enum to `["decode_ledger_meta", "decode_ledger_operations"]` (preserving `schema_version: "1"` compatibility and keeping `decode_ledger_meta` as the default).
- Preserve `AdapterSpec.Operations` allowlist checks in `internal/adapter.NewProductionRegistry`.
- Require an explicit, versioned, exhaustive canonical enum mapping table for `OperationType` (`0..26`) and `OperationResultCode` / `OperationResultTr` before adapter implementation.

### 10.1 Fee-Bump Result Handling (`InnerResultPair`) Within the Passphrase-Free Boundary
In Stellar XDR (`TransactionResultResult`), `InnerResultPair` (`InnerTransactionResultPair { transactionHash, result: InnerTransactionResult { result: InnerTransactionResultResult } }`) is present **only** when the outer `TransactionResultResult.code` is `txFEE_BUMP_INNER_SUCCESS` or `txFEE_BUMP_INNER_FAILED`. For all other outer codes (such as `txSUCCESS`, `txFAILED`, or outer pre-execution validation failures like `txBAD_AUTH` and `txINSUFFICIENT_FEE`), `TransactionResultResult` carries either `results[]` or `void`, and **does not identify the original envelope type** in `tx_set`.

Because `OperationSemanticProjection` (`ops-1`) does not correlate `tx_set` envelopes with `tx_processing` entries (no `network_passphrase`), `ops-1` must **not** emit a boolean `is_fee_bump` that falsely marks an outer-failed fee-bump transaction as non-fee-bump. Instead, every `tx_processing[i]` entry records only facts directly observable from `TransactionResultMeta`:
- **`tx_hash`**: Outer `TransactionResultPair.transactionHash` (never replaced by `InnerResultPair.transactionHash`).
- **`tx_result_code`**: Outer `TransactionResultResult.code` (e.g., `txSUCCESS`, `txFAILED`, `txFEE_BUMP_INNER_SUCCESS`, `txFEE_BUMP_INNER_FAILED`, `txBAD_AUTH`).
- **`has_inner_result`**: `true` iff `tx_result_code` is `txFEE_BUMP_INNER_SUCCESS` or `txFEE_BUMP_INNER_FAILED` (`InnerResultPair` present on the wire); `false` otherwise. (`false` means no inner result is present in the result entry — it does **not** assert the original envelope was not a fee-bump envelope.)
- **`inner_tx_result_code`**: `InnerResultPair.result.result.code` when `has_inner_result == true`; `null` otherwise.
- **`op_result_codes[]`**:
  - **Successful ordinary transaction** (`txSUCCESS`): populated from outer `TransactionResultResult.results[]` (`has_inner_result: false`, `inner_tx_result_code: null`).
  - **Failed ordinary transaction** (`txFAILED` or outer pre-execution failure): populated from outer `TransactionResultResult.results[]` for `txFAILED`, or `[]` for `void` outer failures (`has_inner_result: false`, `inner_tx_result_code: null`).
  - **Successful fee-bump inner execution** (`txFEE_BUMP_INNER_SUCCESS`): populated from `InnerResultPair.result.result.results[]` (`has_inner_result: true`, `inner_tx_result_code: "txSUCCESS"`).
  - **Failed fee-bump inner execution** (`txFEE_BUMP_INNER_FAILED`): populated from `InnerResultPair.result.result.results[]` when inner code is `txFAILED`, or `[]` when inner code is a `void` failure such as `txBAD_AUTH` (`has_inner_result: true`, `inner_tx_result_code` = inner code).
  - **Fee-bump outer validation failure before inner execution** (e.g., outer `txBAD_AUTH`, `txINSUFFICIENT_FEE`): `TransactionResultResult` has the `void` arm, so `has_inner_result: false`, `inner_tx_result_code: null`, `op_result_codes: []`, and `op_meta_count: 0`. The `tx_processing` entry cannot distinguish this from an ordinary transaction's outer failure; ledger-wide fee-bump envelope counts are reported separately in `tx_set_summary.envelope_type_counts.fee_bump`.
- **`op_meta_count` vs `len(op_result_codes[])`**: `op_meta_count` is counted independently from `txApplyProcessing` (`TransactionMeta` `operations[]` across `V0`..`V4`). A pre-operation or mid-transaction failure may yield `op_meta_count <= len(op_result_codes[])`; both values are projected independently without asserting equality.

### 10.2 Projection Guarantees
When `decode_ledger_operations` completes within limits, `OperationSemanticProjection` (`ops-1`) provides bounded cross-SDK parity for:
- Transaction processing summaries (in `tx_processing` order).
- Outer transaction result codes (`tx_result_code`), inner-result presence (`has_inner_result`), and `inner_tx_result_code`.
- Transaction metadata version indicators (`tx_meta_version`: `0..4`) and operation metadata counts (`op_meta_count`).
- Complete per-transaction operation result-code summaries (`op_result_codes[]`).
- Transaction-set envelope summaries (`envelope_count`, `envelope_type_counts`).
- Operation-type histograms (`op_type_counts`, sorted map of canonical `OperationType` names).
- Muxed-source counts (`muxed_source_count`).

### 10.3 Explicit Limitations
This projection **does NOT establish**:
- Per-transaction envelope-to-result correlation (requires `network_passphrase`).
- Whether an outer pre-execution failure (`void` result arm) originated from a fee-bump or ordinary envelope.
- Per-operation identity-to-result attribution.
- Full `MuxedAccount` value parity (only discriminant counting is projected).
- Full `TransactionMeta` semantic parity (`LedgerEntryChange`, `ContractEvent`, and `SCVal` trees are outside scope).

Comparisons using `OperationSemanticProjection` detect **projected-field disagreements**, not complete operation-level semantic agreement.

## 11. Resource and Output Limits
The architecture separates three distinct limit layers and must never conflate them:
1. **Protocol / Request limits (`schemas/adapter-request.schema.json`, pre-decode):**
   - `limits.max_input_bytes` (`1..1,073,741,824` bytes / `1 GiB`; worker default `localfile.DefaultMaxBytes`, CLI `--max-input-bytes`): enforced **before Stage 1/2 decoding** by `ProcessRunner` (`verified.ByteLength() > params.Limits.MaxInputBytes`) and by all three adapters when reading the staged input file (`goingest.LoadAndVerifyInput`, `js-xdr/src/protocol.js`, `rust-xdr/src/protocol.rs`), returning `input_too_large` (never `unknown_discriminant` or `projection_limit_exceeded`).
   - `limits.timeout_ms` (`1..3,600,000` ms) and `limits.max_output_bytes` (`1..1,073,741,824` bytes; worker default `DefaultMaxOutputBytes = 10 MiB` in `internal/adapter/process_runner.go`): subprocess execution and stdout capture bounds.
2. **SDK implementation decoding limits (Stage 2):**
   - Internal recursion depth (`depth`) and exact byte-slice bounds enforced by each pinned SDK during XDR decoding (see Section 12.3); rejections map to `sdk_decode_failure` (`decode.status: "invalid_input"`).
3. **Repository evidence & projection output ceilings (Stage 4 / post-decode):**
   - `evidence.MaxManifestBytes`: `1 MiB` (`1,048,576` bytes) — `evidence.VerifyBundle` bounds `manifest.json` **and every artifact file** (`semantic-projection.json`, `adapter-stdout.json`, `assertions.json`) to `MaxManifestBytes` (`internal/evidence/verify.go`), and `evidence.VerifyComparisonReport` bounds `<comparison_id>.json` to `MaxManifestBytes` (`internal/evidence/compare_v2.go`).
   - Propose **`MaxOperationProjectionBytes = 131072` (`128 KiB`)** as a **per-projection implementation ceiling** alongside **`MaxProjectedOperationTxs = 256`**.
   - *Why `128 KiB` cannot yet be claimed safe for all worst-case reports without Phase 9 Unit 2 measurement:* `WriteComparisonReportV2` serializes with `json.MarshalIndent` and repeats every compared leaf value across all participating adapters (`3` default, up to `MaxComparisonAdapters = 8`) inside `field_comparisons` (`{path, status, values}`) and again inside `discrepancies` (`{path, values, groups, detail}`) whenever adapters disagree, plus `runs[]`, `input`, and metadata overhead. Because each short leaf string (e.g., an operation result code) is wrapped in indented JSON keys and repeated across 3–8 adapters and any discrepancy records, a dense `128 KiB` projection with many short operation-result leaves and widespread mismatches could exceed `MaxManifestBytes` (`1 MiB`).
   - *Mandatory Phase 9 Unit 2 measurement:* Representative and worst-case serialized-size measurements across `OperationSemanticProjection` (`ops-1`) and `ComparisonReportV2` (3-way and 8-way, match and mismatch) are **mandatory in Phase 9 Unit 2**. If worst-case report expansion exceeds `MaxManifestBytes` (`1 MiB`), Phase 9 Unit 2 must lower `MaxOperationProjectionBytes` (or `MaxProjectedOperationTxs`) before adapter implementation proceeds.
- **No silent per-transaction operation truncation:** For every included transaction, `op_result_codes[]` **must** preserve the transaction's complete operation result-code list (subject to the Stellar protocol's maximum operations per transaction, `100`).
- **Explicit incomplete / limit-exceeded outcome:** If a ledger exceeds `MaxProjectedOperationTxs` (`256` proposed at design time; calibrated to **`32`** in Unit 2), exceeds `MaxProjectedOperationsTotal` (**`200`** in Unit 2), or the serialized `OperationSemanticProjection` exceeds `MaxOperationProjectionBytes` (`131,072` bytes proposed at design time; calibrated to **`24,576` bytes** in Unit 2), the adapter **must not** emit partial `op_result_codes[]` or silently truncate and report success. Instead, it must return `semantic_projection: null` with a structured `projection_limit_exceeded` diagnostic, causing the worker/comparison to report `inconclusive` or `failed` — **never** `match` or `pass` based on partial data.
- **As-Built Unit 2 Empirical Calibration (`docs/architecture/operation-projection-ops1.md`):** Phase 9 Unit 2 empirical measurements (`internal/evidence/op_budget_test.go`) established that `256` operations under worst-case 8-way mismatch exceeded `MaxManifestBytes` (`1,074,646` B `> 1 MiB`). The final calibrated ceilings enforced across Go, JavaScript, and Rust are `MaxProjectedOperationTxs = 32` (applied strictly to `tx_processing`, not `tx_set_summary.envelope_count`), `MaxProjectedOperationsTotal = 200`, and `MaxOperationProjectionBytes = 24576` (`24 KiB`), keeping worst-case 8-way mismatch `ComparisonReportV2` outputs at `897,938` B (`> 150 KiB` below `1 MiB`).

## 12. Deterministic Error Semantics and Classification Procedure
Inspection of the three Phase 8 decoders (`internal/adapter/goingest/decoder.go` with `go-stellar-sdk v0.9.0`, `adapters/js-xdr-adapter/src/decoder.js` with `@stellar/stellar-sdk@17.4.0`, and `adapters/rust-xdr-adapter/src/decoder.rs` with `stellar-xdr = "=30.0.0"`) and their generated XDR definitions (`xdr/xdr_generated.go`, `xdr/generated/*.js`, `src/generated/*.rs`) requires distinguishing **reachable wire-XDR behavior**, **existing Phase 8 defensive validator behavior**, and the **normative Phase 9 classification rule**:

### 12.1 Reachable Wire-XDR Behavior Under Pinned SDKs
- **Step 1 (outer discriminant):** All three decoders check `len < 4` (`invalid_input`) and inspect the 4-byte big-endian `LedgerCloseMeta` outer discriminant, classifying values outside `{0, 1, 2}` as `unsupported_type`.
- **Step 2 (full SDK decode):** Across all seven inspected inner XDR unions/enums (`GeneralizedTransactionSet` [`V1`], `TransactionPhase` [`V0`, `V1`], `TxSetComponent` [`TxsetCompTxsMaybeDiscountedFee`], `TransactionEnvelope` [`TxV0`, `Tx`, `TxFeeBump`], `OperationBody` [27 variants], `TransactionResultResult` [20 variants], and `TransactionMeta` [`V0`..`V4`]), Go `DecodeFrom` (`xdr.SafeUnmarshal`), JS `fromXdr`, and Rust `from_xdr(..., Limits { depth: 500, len })` represent the **exact same variant sets** and **all reject unknown inner discriminants inside Step 2 decoding** (`invalid_input`), alongside malformed XDR, truncated payloads, and trailing bytes.
- **No reachable shared `out_of_projection_scope` case exists under the current pinned SDKs:** Every variant represented by `go-stellar-sdk v0.9.0`, `@stellar/stellar-sdk@17.4.0`, and `stellar-xdr = "=30.0.0"` for the seven inspected types is within `ops-1`'s declared projection scope. `out_of_projection_scope` remains a future compatibility guard, not a currently demonstrated reachable case.

### 12.2 Existing Phase 8 Defensive Post-Decode Validator Behavior (Not Modified)
The existing Phase 8 `decode_ledger_meta` validators contain defensive post-decode branches that do **not** reflect reachable wire-XDR variants and are **not** uniform across Go, JS, and Rust on synthetic in-memory structs:
- **Go (`validateGeneralizedTxSet` in `internal/adapter/goingest/decoder.go`):** Checks `txSet.V != 1 || txSet.V1TxSet == nil` and `switch phase.V` `default:`, returning `ErrUnsupportedXDRVariant` (`unsupported_type`) even for a synthetic nil `V1TxSet` arm, while other nil-payload checks (`lcm.V0 == nil`, `lcm.V1 == nil`, `lcm.V2 == nil`, `phase.V0Components == nil`, `comp.TxsMaybeDiscountedFee == nil`, `phase.ParallelTxsComponent == nil`) and `envelopeCount != txProcessingCount` return `ErrXDRDecodeFailed` (`invalid_input`).
- **JavaScript (`validateDecodedStructure` in `adapters/js-xdr-adapter/src/decoder.js`):** Checks `!meta.txSet || meta.txSet.type !== "v1TxSet" || !meta.txSet.v1TxSet`, `comp.type !== "txsetCompTxsMaybeDiscountedFee" || !comp.txsMaybeDiscountedFee`, and `switch (phase.type)` `default:`, returning `unsupported_type` even for a missing `v1TxSet` or `txsMaybeDiscountedFee` payload, while missing-array/field checks (`txProcessing`, `phases`, `v0Components`, `parallelTxsComponent.executionStages`) and `txSetEnvelopeCount !== meta.txProcessing.length` return `invalid_input`.
- **Rust (`count_generalized_tx_set` in `adapters/rust-xdr-adapter/src/decoder.rs`):** Matches exhaustive `stellar-xdr` enums (`V1`, `V0|V1`, `TxsetCompTxsMaybeDiscountedFee`) whose inner payloads are non-nullable; post-decode checks only emit `invalid_input` (`tx_processing_count_mismatch`, `tx_count_overflow`).
- **Unreachability from valid wire XDR:** Under the pinned SDKs, `GeneralizedTransactionSet.DecodeFrom` (Go) allocates `V1TxSet` whenever `V == 1` and errors otherwise, and `GeneralizedTransactionSet.fromXdrObject` (JS) constructs `GeneralizedTransactionSetV1TxSet` only for `v === 1` and throws `XdrError` otherwise (and analogously for `TransactionPhase` and `TxSetComponent`). Therefore, neither `txSet.V1TxSet == nil` nor `!meta.txSet.v1TxSet` nor an unknown `TransactionPhase`/`TxSetComponent` arm can be produced by successful decoding of valid wire XDR. Those defensive branches do **not** prove a valid wire-level excluded variant.

### 12.3 Normative Phase 9 Sequential Classification Procedure (`decode_ledger_operations`)
The following sequential procedure is the **normative Phase 9 requirement** for the new `decode_ledger_operations` implementation across Go, JavaScript, and Rust (and is not a claim that all existing Phase 8 defensive branches already implement it). Classification is strictly sequential: an earlier stage terminates classification immediately, and later-stage checks are never executed when an earlier stage fails — later-stage failures cannot override an earlier-stage classification (in particular, `sdk_decode_failure` does **not** globally override an unknown outer discriminant):

1. **Stage 1 — Outer framing:**
   - Raw wire-level discriminant inspection is permitted **only** at the top-level 4-byte `LedgerCloseMeta` union discriminant.
   - Fewer than four bytes (`len(input) < 4`): terminate immediately with **`sdk_decode_failure`** (`decode.status: "invalid_input"`, exit `3`, diagnostic `truncated_xdr_discriminant`).
   - Unknown outer discriminant (4-byte big-endian signed `int32` outside `{0, 1, 2}`): terminate immediately with **`unknown_discriminant`** (`decode.status: "unsupported_type"`, exit `3`, diagnostic `unknown_discriminant`).
   - Known outer discriminant (`{0, 1, 2}`): continue to Stage 2.
2. **Stage 2 — Full SDK decoding & SDK implementation limits:**
   - Invoke `xdr.SafeUnmarshal` (Go), `xdr.LedgerCloseMeta.fromXdr` (JS), or `LedgerCloseMeta::from_xdr(..., Limits { depth: 1500, len: raw_bytes.len() })` (Rust).
   - **Cross-SDK decoding-limit contract & documented SDK capabilities:**
     - *Input byte bound:* All three adapters enforce the same request-configured `limits.max_input_bytes` **before** Stage 1/2 decoding (`input_too_large`). Within Stage 2, Go `xdr.SafeUnmarshal` (via `bytes.Reader.Len()`), JS `fromXdr` (over the bounded `Uint8Array`), and Rust `Limits { len: raw_bytes.len() }` all bound decoding to the exact loaded byte slice and reject trailing bytes.
     - *Nesting/depth bound:* Go `xdr.SafeUnmarshal` uses `xdr.DefaultDecodeOptions` (`DecodeDefaultMaxDepth = 1500`), and JS `LedgerCloseMeta.fromXdr` uses `@stellar/js-xdr`'s `DEFAULT_MAX_DEPTH = 1500` (and `XdrValue.fromXdr` in `@stellar/stellar-sdk@17.4.0` does **not** expose a `maxDepth` parameter). In Phase 8 `decode_ledger_meta`, `rust-xdr` uses `DEFAULT_XDR_DEPTH_LIMIT = 500` (`adapters/rust-xdr-adapter/src/decoder.rs`); for Phase 9 `decode_ledger_operations`, `rust-xdr` should configure `Limits { depth: 1500, len: raw_bytes.len() }` to align the nominal depth ceiling with Go and JS without modifying Phase 8 `decode_ledger_meta`.
     - *Residual SDK depth-counting & memory-limit asymmetry:* Because Go (`DecodeFrom`), JS (`@stellar/js-xdr` `Reader.#depth`), and Rust (`stellar-xdr` `Limits.depth`) increment/decrement recursion depth at slightly different AST/codec boundaries, exact 1:1 depth parity at extreme adversarial nesting (`~1500` deep `SCVal` trees) is **not** claimed. For memory and execution controls: `limits.max_input_bytes` bounds input size and is enforced before decoding; `limits.max_output_bytes` bounds captured adapter stdout; `limits.timeout_ms` bounds subprocess wall-clock execution; and `ProcessRunner` provides allowlisted subprocess execution, per-run staging, restrictive file permissions, and a minimal environment, without enforcing OS-level process-memory ceilings. Go's `DecodeOptions.MaxMemoryBytes` is an SDK capability (Phase 8 `go-ingest` uses `xdr.SafeUnmarshal` without passing an explicit per-run memory budget), and neither JS `fromXdr` nor Rust `stellar-xdr::Limits` exposes equivalent SDK-level memory controls. Consequently, the existing request and process controls do **not** establish a hard, uniform cross-adapter process-memory ceiling; deployments requiring a hard memory ceiling must enforce it at the host or container level (for example, through appropriate OS resource controls).
   - Malformed, truncated (after the 4-byte outer discriminant), trailing-byte, SDK depth/length-limit-exceeded, or unknown-inner-discriminant input rejected by the SDK: terminate immediately with **`sdk_decode_failure`** (`decode.status: "invalid_input"`, exit `3`).
   - *Intentionally sacrificed distinction:* Because the pinned SDKs reject unknown inner discriminants inside Stage 2 without exposing a uniform inner-discriminant error type, this architecture **intentionally sacrifices** distinguishing an unknown inner discriminant rejected during Stage 2 from a malformed enclosing XDR structure. Both map conservatively to `sdk_decode_failure` (`invalid_input`) so Go, JS, and Rust never disagree.
   - Successful decode: continue to Stage 3.
3. **Stage 3 — Structural validation:**
   - Inspect the decoded SDK struct for structural consistency.
   - Nil expected arms, missing required payloads, inconsistent fields, or `tx_set` / `tx_processing` transaction-count mismatch: terminate immediately with **`sdk_decode_failure`** (`decode.status: "invalid_input"`, exit `3`). Invalid or inconsistent structures must **never** be classified as `out_of_projection_scope` merely because a defensive validator rejects them.
   - Valid and consistent structure: continue to Stage 4.
4. **Stage 4 — Projection-scope validation:**
   - A valid, successfully decoded, consistently recognized variant intentionally excluded from `ops-1`'s declared projection scope (satisfying all four conditions: valid under pinned XDR definitions, decoded by all three pinned SDKs, recognized consistently by Go/JS/Rust, and intentionally excluded from `ops-1`): classify as **`out_of_projection_scope`** (`decode.status: "unsupported_type"`, exit `3`, diagnostic `out_of_projection_scope`).
   - Under the current pinned SDKs (`go-stellar-sdk v0.9.0`, `@stellar/stellar-sdk@17.4.0`, `stellar-xdr = "=30.0.0"`), **no concrete shared case satisfies all four conditions**; Stage 4 `out_of_projection_scope` is therefore unreachable from valid XDR inputs today and is retained strictly as a forward-compatibility guard for future SDK upgrades.
5. **Comparison outcome:**
   - Multi-way comparison reports `status: "failed"` whenever any required adapter returns `execution.status != "completed"` or `decode.status != "success"`. Only when all required adapters return `decode.status: "success"` and valid projections do differing fields produce `status: "mismatch"` (**projected-field disagreement**).

## 13. Historical Fixture Provenance Requirements
AWS Public Blockchain archives are a **candidate upstream source**, not a pre-verified fixture inventory. Before any historical fixture is accepted into the Phase 9 corpus, it must be retrieved, extracted, directly inspected for target XDR features, decoded by all three pinned SDKs, and documented with:
1. **Network**, **Ledger sequence**, and **Protocol version**.
2. **Expected `LedgerCloseMeta` variant** and **Expected `TransactionMeta` variant(s)**.
3. **Targeted protocol feature actually present** (proven via direct XDR inspection and explicit assertions, never inferred from protocol version alone).
4. **Exact source object locator** and **Reproducible retrieval/extraction commands**.
5. **Extracted byte length**, **SHA-256 checksum**, and **Licensing/redistribution assessment** (keeping raw multi-megabyte XDR captures outside Git).

## 14. Backward Compatibility, Security, and Reproducibility
- **Frozen v1:** `LedgerSemanticProjection` v1 (`projection_version: "1"`) is untouched; `CanonicalProjectionHash` for v1 is unchanged.
- **Evidence & Report Compatibility:** Existing Phase 6/7/8 v1 evidence bundles and v1.0.0/v2.0.0 comparison reports remain 100% verifiable without modification.
- **Security:** Input size is bounded before decoding by `limits.max_input_bytes`, execution duration is bounded by `limits.timeout_ms`, and captured stdout is bounded by `limits.max_output_bytes` in `adapter-request.schema.json`; these controls do not provide an OS-level memory sandbox (hard process-memory ceilings, if required, must be enforced at the host or container level). Stage 2 decoding uses `xdr.SafeUnmarshal` (`DecodeDefaultMaxDepth = 1500`) in `go-ingest`, `@stellar/js-xdr` (`DEFAULT_MAX_DEPTH = 1500`) in `js-xdr`, and `LedgerCloseMeta::from_xdr` with `Limits { depth: 1500, len }` in Phase 9 `rust-xdr` (`decode_ledger_meta` retains `depth: 500` unchanged); `ProcessRunner` retains allowlisted subprocess execution, `0700`/`0400` per-run staging, and stripped env; `reportsafety.ValidateValue` runs before any persistence.

## 15. Consequences
- **Positive:** Adds bounded operation-level cross-SDK parity without breaking v1, smuggling `network_passphrase`, or conflating fee-bump outer/inner results.
- **Costs / Limitations:** Requires maintaining a versioned canonical enum mapping table across Go/JS/Rust and retrieving/verifying concrete historical Pubnet samples in Phase 9 Unit 1.

## 16. Phase 9 Implementation Boundaries (Candidate Units)
1. **Unit 0:** Accept ADR-003 and create Phase 9 feature branch.
2. **Unit 1:** Historical fixture inventory & direct XDR feature verification across all 3 SDKs (Protocols 13, 18/19, 20, 23+).
3. **Unit 2:** `OperationSemanticProjection` (`ops-1`) contract, exhaustive canonical enum mapping table, schema, `MaxOperationProjectionBytes` budget, and `adapter-request.schema.json` `operation` extension.
4. **Unit 3:** Go adapter (`go-ingest`) `decode_ledger_operations` + tests.
5. **Unit 4:** JavaScript adapter (`js-xdr`) `decode_ledger_operations` + tests.
6. **Unit 5:** Rust adapter (`rust-xdr`) `decode_ledger_operations` + tests.
7. **Unit 6:** Multi-way operation-level comparison & worker `--operation` integration.
8. **Unit 7:** Authentic historical multi-protocol parity verification.
9. **Unit 8:** CI, documentation, clean-clone verification, and `PROJECT-STATUS.md`.

## 17. Acceptance Criteria

### 17.1 ADR-003 Acceptance Criteria (Architecture Review Gate)
ADR-003 may move from **Proposed** to **Accepted** when independent architectural review confirms:
1. Bounded scope (`Option D`), `ops-1` opt-in versioning (`Option 3`), and explicit limitations are sufficiently defined.
2. Fee-bump `InnerResultPair` handling (`has_inner_result`, `inner_tx_result_code`, `op_result_codes[]`, and `op_meta_count` independence) does not infer missing envelope data across the passphrase-free boundary.
3. Normative Phase 9 sequential error classification procedure (Stage 1 outer framing -> Stage 2 full SDK decoding -> Stage 3 structural validation -> Stage 4 projection-scope validation, where an earlier stage terminates classification) cleanly separates protocol/request limits (`limits.max_input_bytes`), SDK decoding limits (`depth`, `len`), and projection-output limits (`MaxOperationProjectionBytes`, `MaxProjectedOperationTxs`), documents the residual SDK depth-counting and memory-limit asymmetries without inventing unsupported SDK capabilities, distinguishes reachable wire-XDR behavior from existing Phase 8 defensive validator behavior, classifies unknown inner discriminants and post-decode structural inconsistencies as `sdk_decode_failure` (`invalid_input`), reserves `out_of_projection_scope` strictly for demonstrably valid, consistently recognized, intentionally excluded variants (acknowledging no shared reachable case exists under the current pinned SDKs), and is implementable consistently across Go, JS, and Rust in `decode_ledger_operations`.
4. Proposed per-projection ceiling (`MaxOperationProjectionBytes = 131072` / `128 KiB`), `MaxProjectedOperationTxs = 256`, complete per-transaction `op_result_codes[]`, explicit incomplete-result behavior, and mandatory Phase 9 Unit 2 `ComparisonReportV2` size-expansion measurement are defined.
5. Six-dimension historical fixture provenance methodology and Phase 9 candidate units are testable without requiring Phase 9 implementation evidence upfront.

### 17.2 Phase 9 Implementation Completion Criteria (Post-Implementation Gate)
Phase 9 is complete only after implementation produces:
1. A concrete, reproducible historical fixture inventory with all six evidence dimensions `verified`.
2. Direct XDR inspection and explicit assertions proving each targeted historical feature is present.
3. Evidence that all three pinned SDKs decode every selected fixture.
4. A versioned, exhaustive canonical enum mapping table with cross-SDK tests across Go, JS, and Rust.
5. Representative and worst-case serialized-size measurements for `OperationSemanticProjection` (`ops-1`) and `ComparisonReportV2`, plus passing tests proving the final report remains within `MaxManifestBytes` (`1 MiB`), oversized/incomplete projections fail safely, and silent truncation of `op_result_codes[]` or partial `match`/`pass` is prevented.
6. Passing cross-SDK boundary and classification tests for `decode_ledger_operations` verifying identical outcomes across Go, JavaScript, and Rust for behaviors observable under the pinned SDKs: `limits.max_input_bytes` exact-boundary enforcement (`N` vs `N+1` bytes -> pre-decode `input_too_large`), known outer and inner discriminants (`success`), unknown outer discriminants (`unknown_discriminant` / `unsupported_type`), unknown inner union and enum discriminants rejected in Stage 2 (`sdk_decode_failure` / `invalid_input`), truncation before and after the outer discriminant (`sdk_decode_failure` / `invalid_input`), trailing bytes and malformed enclosing structures (`sdk_decode_failure` / `invalid_input`), deeply nested valid XDR within practical protocol depth (`success`) and over-limit inputs (`sdk_decode_failure` / `invalid_input`), post-decode structural inconsistencies such as nil expected arms, missing payloads, or `tx_set` / `tx_processing` count mismatches (`sdk_decode_failure` / `invalid_input`), and `MaxProjectedOperationTxs` / `MaxOperationProjectionBytes` exceeded (`projection_limit_exceeded`). (`out_of_projection_scope` tests are required only if a future pinned SDK update introduces a valid, shared, excluded variant.)
7. Passing regression tests proving existing v1 evidence bundles and v1.0.0/v2.0.0 comparison reports remain verifiable unchanged.

*As-Built Gate Status (Phase 9 Units 0–8 Merged in PR #4, `ccbd60eb91f2f70017a5044b2f464e08455bef43`):* All seven completion criteria were satisfied and merged into `main`, with the documented Unit 7 scope qualifications (Pubnet `50496895` for Protocol `20` `LedgerCloseMetaV1` + `TransactionMetaV3`; Testnet `5818357` and `6059628` for Operations `25` and `26` and Protocol `30` `LedgerCloseMetaV2`; owner-approved `2026-12-09` waiver for complete-`LedgerCloseMeta` `TransactionMetaV0`/`V1`; raw captures kept external to Git per policy; see `PROJECT-STATUS.md` and `docs/validation/unit7-scope-decision.md`).

## 18. Open Questions (Resolved in Phase 9 Implementation)
1. **Design-time question:** Does `MaxOperationProjectionBytes = 131072` (`128 KiB`) keep worst-case 3-way and 8-way `ComparisonReportV2` outputs (including `field_comparisons` and `discrepancies`) within `MaxManifestBytes` (`1 MiB`), or must Phase 9 Unit 2 lower the ceiling?
   - **Resolved (Unit 2):** Lowered to `MaxProjectedOperationTxs = 32`, `MaxProjectedOperationsTotal = 200`, and `MaxOperationProjectionBytes = 24576` (`24 KiB`), yielding `897,938` B worst-case 8-way mismatch (`<= 1 MiB`); see `docs/architecture/operation-projection-ops1.md`.
2. **Design-time question:** Which exact historical Pubnet ledger sequences (verified via direct XDR inspection and archive cross-checks) will be selected in Phase 9 Unit 1 for Protocols 13, 18/19, 20, and 23?
   - **Resolved (Units 1 & 7):** Verified Pubnet captures `20000000` (P10), `25000000` (P11), `29000000` (P12), `30500000` (P13), `38500001`/`38500002` (P18), `50496895` (P20, SCP-anchored Core `30.0.0` non-backfill replay with `26/26` `TransactionMetaV3`), `50500000`/`51500017` (P20), `58500000` (P22), and `65695081`/`65695102` (P30), plus Testnet Protocol `30` captures `5818357` (Op `25`) and `6059628` (Op `26`), with complete-`LedgerCloseMeta` `TransactionMetaV0`/`V1` formally waived by owner decision (`2026-12-09`); see `docs/validation/historical-fixture-inventory.md` and `docs/validation/unit7-scope-decision.md`.

## 19. References
- `PROJECT-STATUS.md`
- `docs/architecture/adr-001-js-adapter-integration.md`
- `docs/architecture/adr-002-rust-xdr-conformance.md`
- `docs/architecture/adapter-protocol.md`
- `docs/architecture/cross-sdk-comparison.md`
- `docs/architecture/operation-projection-ops1.md`
- `docs/validation/ledger-sample-65695102.md`
- `docs/validation/historical-fixture-inventory.md`
- `docs/validation/unit7-scope-decision.md`
- Stellar Protocol CAPs (`stellar/stellar-protocol`): CAP-0015, CAP-0019, CAP-0021, CAP-0027, CAP-0038, CAP-0040, CAP-0046, CAP-0057, CAP-0063, CAP-0067
- Stellar XDR (`stellar/stellar-xdr`): `Stellar-ledger.x`, `Stellar-transaction.x`
