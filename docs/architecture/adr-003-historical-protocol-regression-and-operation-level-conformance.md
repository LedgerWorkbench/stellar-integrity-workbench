# ADR-003: Historical Protocol Regression and Operation-Level Conformance

## 1. Title
Historical Protocol Regression Corpus and Bounded Operation-Level Cross-SDK Conformance

## 2. Status
**Proposed** (final corrective revision; awaiting independent architectural review — Phase 9 implementation is not yet authorized)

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
- Separate wire-level unknown discriminants, SDK decode failures, and valid out-of-scope values with explicit precedence rules.

## 6. Non-Goals
- **No `network_passphrase` / envelope-hash correlation:** Matching individual `tx_set` envelopes to `tx_processing` results by transaction hash is out of scope without a separately approved architectural decision for Protocol v2.
- **No claim of complete operation-level semantic parity:** Bounded summary parity does not prove full operation-body, `MuxedAccount` value, or `TransactionMeta` tree equivalence.
- **No full operation-body or ledger-entry-change projection:** Arbitrary Soroban host-function arguments, `LedgerEntryChange` blobs, and `SCVal` trees are excluded.
- **No SCP consensus replay, Horizon/RPC indexing, or committing multi-megabyte binary XDR captures to Git.**
- **No replacement of `ProcessRunner`'s subprocess isolation model.**

## 7. Existing Architectural Constraints
- **Worker (`cmd/workbench-worker`):** Validates corpus manifests (`reportsafety.ValidateJSON` + `corpus.ValidateManifestBytes`), verifies local XDR inputs (`localfile.Store` with `os.Root`), runs allowlisted adapters via `ProcessRunner`, evaluates assertions (`internal/assertion`), writes immutable `O_EXCL` `0400` bundles (`internal/evidence`), and compares projections (`CompareProjectionsMulti`, `WriteComparisonReportV2`).
- **Protocol v1 (`schemas/adapter-request.schema.json`, `schemas/adapter-result.schema.json`):** Restricts `operation` to `["decode_ledger_meta"]` and `input_format` to `["LedgerCloseMeta"]`, with `semantic_projection` typed as `["object", "null"]`. Does not include `network_passphrase`.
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
| Pre-P13 Classic (`LedgerCloseMetaV0`) | `LedgerCloseMetaV0`, `ENVELOPE_TYPE_TX_V0`, `TransactionMetaV0`/`V1` | `verified` (Stellar XDR) | `verified` (Go/JS/Rust) | `pending` | `pending` | `pending` | `pending` |
| Protocol 13 (CAP-0015, CAP-0019, CAP-0027) | `ENVELOPE_TYPE_TX_FEE_BUMP`, `InnerResultPair`, `KEY_TYPE_MUXED_ED25519` | `verified` ([Protocol 13](https://developers.stellar.org/docs/learn/encyclopedia/network-configuration/protocol-13)) | `verified` (Go/JS/Rust) | `pending` | `pending` | `pending` | `pending` |
| Protocol 18 (CAP-0038 AMMs) | `LIQUIDITY_POOL_DEPOSIT` (22), `LIQUIDITY_POOL_WITHDRAW` (23) | `verified` ([CAP-0038](https://github.com/stellar/stellar-protocol/blob/master/core/cap-0038.md)) | `verified` (Go/JS/Rust) | `pending` | `pending` | `pending` | `pending` |
| Protocol 19 (CAP-0021, CAP-0040) | `PreconditionsV2`, `ED25519_SIGNED_PAYLOAD` | `verified` ([CAP-0021](https://github.com/stellar/stellar-protocol/blob/master/core/cap-0021.md)) | `verified` (Go/JS/Rust) | `pending` | `pending` | `pending` | `pending` |
| Protocol 20 (CAP-0046 Soroban) | `LedgerCloseMetaV1`, `TransactionMetaV3`, ops `24`–`26` | `verified` ([Protocol 20](https://developers.stellar.org/docs/learn/encyclopedia/network-configuration/protocol-20)) | `verified` (Go/JS/Rust) | `pending` | `pending` | `pending` | `pending` |
| Protocol 23 "Whisk" (CAP-0057, CAP-0063, CAP-0067) | `ParallelTxsComponent` (`TransactionPhase::V1`), `TransactionMetaV4` | `verified` ([Protocol 23](https://stellar.org/blog/developers/stellar-protocol-23-whisk)) | `verified` (Go/JS/Rust) | `pending` | `pending` | `pending` | `pending` |
| Pubnet Ledger `65695102` (Protocol 30) | `LedgerCloseMetaV2` header & 221 tx hashes (`Projection v1` only) | `verified` (Protocol 30) | `verified` (Go/JS/Rust) | `verified` (`1,653,776` B, `031687...`) | `verified` for `LedgerCloseMetaV2` (`not verified` for `ParallelTxsComponent` / `TransactionMetaV4`) | `verified` (`LedgerSemanticProjection` v1 only; `pending` for `ops-1`) | `verified` (`docs/validation/ledger-sample-65695102.md`) |

**Clarification on Ledger `65695102`:** Ledger `65695102` is Protocol 30 and currently proves 3-SDK `LedgerSemanticProjection` v1 parity (`cmp_28486388ead51cf5422aa0d364a0e9a7`, 233/233 fields match). It does **not**, by itself, verify Protocol 23-specific `ParallelTxsComponent` or `TransactionMetaV4` structures without direct XDR inspection and explicit assertions.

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

### 10.1 Fee-Bump Result Handling (`InnerResultPair`)
In `TransactionResultResult`, fee-bump transactions use `txFEE_BUMP_INNER_SUCCESS` or `txFEE_BUMP_INNER_FAILED` with `InnerResultPair` (`InnerTransactionResultPair { transactionHash, result: InnerTransactionResult { result: InnerTransactionResultResult } }`). For every `tx_processing[i]` entry, `OperationSemanticProjection` (`ops-1`) populates fields strictly as follows:
- **`tx_hash`**: Outer `TransactionResultPair.transactionHash` (never replaced by `InnerResultPair.transactionHash`).
- **`tx_result_code`**: Outer `TransactionResultResult.code` (e.g., `txSUCCESS`, `txFAILED`, `txFEE_BUMP_INNER_SUCCESS`, `txFEE_BUMP_INNER_FAILED`, `txBAD_AUTH`).
- **`is_fee_bump`**: `true` iff outer `code` is `txFEE_BUMP_INNER_SUCCESS` or `txFEE_BUMP_INNER_FAILED`. (If a fee-bump envelope fails outer validation before inner execution — e.g., outer `txBAD_AUTH` — `TransactionResultResult` carries no `InnerResultPair`, so `is_fee_bump` is `false` in `tx_processing`.)
- **`inner_tx_result_code`**: `InnerResultPair.result.result.code` when `is_fee_bump == true`; `null` otherwise.
- **`op_result_codes[]`**:
  - Outer `txSUCCESS` or `txFAILED`: populated from outer `TransactionResultResult.results[]`.
  - `is_fee_bump == true` (`txFEE_BUMP_INNER_SUCCESS` or `txFEE_BUMP_INNER_FAILED`): populated from `InnerResultPair.result.result.results[]` (which is non-empty when inner `code` is `txSUCCESS` or `txFAILED`, and `[]` for inner pre-operation failures such as `txBAD_AUTH`).
  - All other outer codes (`void` arm): `[]`.
- **`op_meta_count` vs `len(op_result_codes[])`**: `op_meta_count` is counted independently from `txApplyProcessing` (`TransactionMeta` `operations[]` across `V0`..`V4`). A pre-operation or mid-transaction failure may yield `op_meta_count <= len(op_result_codes[])`; both values are projected independently without asserting equality.

### 10.2 Projection Guarantees
When `decode_ledger_operations` completes within limits, `OperationSemanticProjection` (`ops-1`) provides bounded cross-SDK parity for:
- Transaction processing summaries (in `tx_processing` order).
- Outer transaction result codes (`tx_result_code`), fee-bump indicators (`is_fee_bump`), and `inner_tx_result_code`.
- Transaction metadata version indicators (`tx_meta_version`: `0..4`) and operation metadata counts (`op_meta_count`).
- Complete per-transaction operation result-code summaries (`op_result_codes[]`).
- Transaction-set envelope summaries (`envelope_count`, `envelope_type_counts`).
- Operation-type histograms (`op_type_counts`, sorted map of canonical `OperationType` names).
- Muxed-source counts (`muxed_source_count`).

### 10.3 Explicit Limitations
This projection **does NOT establish**:
- Per-transaction envelope-to-result correlation (requires `network_passphrase`).
- Per-operation identity-to-result attribution.
- Full `MuxedAccount` value parity (only discriminant counting is projected).
- Full `TransactionMeta` semantic parity (`LedgerEntryChange`, `ContractEvent`, and `SCVal` trees are outside scope).

Comparisons using `OperationSemanticProjection` detect **projected-field disagreements**, not complete operation-level semantic agreement.

## 11. Resource and Output Limits
- **No silent per-transaction operation truncation:** For every included transaction, `op_result_codes[]` **must** preserve the transaction's complete operation result-code list (subject to the Stellar protocol's maximum operations per transaction, `100`).
- **Dedicated projection output budget:** Define a dedicated serialized-output budget for `OperationSemanticProjection` (e.g., `MaxOperationProjectionBytes`, distinct from `MaxManifestBytes` and distinct from `ProcessRunner` `max_output_bytes`), alongside a bounded transaction-count cap (e.g., `MaxProjectedOperationTxs = 256`).
- **Explicit incomplete / limit-exceeded outcome:** If a ledger exceeds the transaction cap or the serialized `OperationSemanticProjection` exceeds `MaxOperationProjectionBytes`, the adapter **must not** emit partial `op_result_codes[]` or silently truncate and report success. Instead, it must return `semantic_projection: null` with a structured limit-exceeded diagnostic, causing the worker/comparison to report `inconclusive` or `failed` — **never** `match` or `pass` based on partial data.

## 12. Error Semantics and Classification Precedence
Adapters and the worker must classify errors using three mutually exclusive categories evaluated in strict precedence order (1 -> 2 -> 3):

1. **Precedence 1 — `sdk_decode_failure` (`decode.status: "invalid_input"`, exit code `3`):**
   - *Definition:* Bytes cannot be decoded as valid XDR by the pinned SDK (truncated input before discriminant, malformed body, trailing XDR bytes, depth/length limit exceeded, or internal XDR framing error).
   - *Cross-SDK mapping:* Go `xdr.SafeUnmarshal` failure (excluding unrecognized union/enum discriminants), JS `fromXdr` throw (after discriminant pre-check), Rust `from_xdr` length/depth/IO/invalid error (excluding unrecognized discriminant).
2. **Precedence 2 — `unknown_discriminant` (`decode.status: "unsupported_type"` with `unknown_discriminant` diagnostic, exit code `3`):**
   - *Definition:* An integer union/enum discriminant on the wire is unrecognized by the pinned SDK's XDR definition (e.g., `LedgerCloseMeta` outer discriminant outside `0..2`, unknown `OperationType`, unknown `OperationResultCode`, or unknown `TransactionMeta` discriminant) in an otherwise framed stream.
   - *Cross-SDK consistency:* Adapters pre-check or inspect the discriminant before/alongside SDK decoding so an unrecognized wire value is not collapsed into generic `out_of_projection_scope`.
3. **Precedence 3 — `out_of_projection_scope` (`decode.status: "unsupported_type"` with `out_of_projection_scope` diagnostic, exit code `3`):**
   - *Definition:* The value **is valid and recognized by the pinned SDK**, but is intentionally outside `OperationSemanticProjection` (`ops-1`) scope (e.g., a valid future `TransactionMetaV5` or `LedgerCloseMetaV3` supported by a newer SDK but excluded from `ops-1`).

When an operational failure occurs (any adapter returns `execution.status != "completed"` or `decode.status != "success"`), multi-way comparison **must** report `status: "failed"`. Only when all required adapters return `decode.status: "success"` and valid `OperationSemanticProjection` do differing fields produce `status: "mismatch"` (**projected-field disagreement**).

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
- **Security:** `rust-xdr` enforces `Limits { depth: 500, len }`; `go-ingest` uses `xdr.SafeUnmarshal`; `js-xdr` enforces `max_input_bytes` and `TimeoutMs`; `ProcessRunner` retains `0700`/`0400` per-run staging and stripped env; `reportsafety.ValidateValue` runs before any persistence.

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
2. Fee-bump `InnerResultPair` handling and `op_meta_count` independence are unambiguous.
3. Three-category error semantics and classification precedence (`sdk_decode_failure` > `unknown_discriminant` > `out_of_projection_scope`) are implementable consistently across Go, JS, and Rust.
4. `MaxOperationProjectionBytes` and no-silent-truncation rules are defined.
5. Six-dimension historical fixture provenance methodology and Phase 9 candidate units are testable without requiring Phase 9 implementation evidence upfront.

### 17.2 Phase 9 Implementation Completion Criteria (Post-Implementation Gate)
Phase 9 is complete only after implementation produces:
1. A concrete, reproducible historical fixture inventory with all six evidence dimensions `verified`.
2. Direct XDR inspection and explicit assertions proving each targeted historical feature is present.
3. Evidence that all three pinned SDKs decode every selected fixture.
4. A versioned, exhaustive canonical enum mapping table with cross-SDK tests across Go, JS, and Rust.
5. Passing tests for output limits (`MaxOperationProjectionBytes`, complete `op_result_codes[]` per tx) and incomplete-result behavior.
6. Passing tests for all three error categories and overlapping/ambiguous classification boundaries.
7. Passing regression tests proving existing v1 evidence bundles and v1.0.0/v2.0.0 comparison reports remain verifiable unchanged.

## 18. Open Questions
1. What exact byte ceiling should `MaxOperationProjectionBytes` enforce (e.g., `512 KiB` vs `1 MiB`) so `OperationSemanticProjection` and comparison reports stay comfortably within `MaxManifestBytes`?
2. Which exact historical Pubnet ledger sequences (verified via direct XDR inspection and Horizon/archive cross-checks) will be selected in Phase 9 Unit 1 for Protocols 13, 18/19, 20, and 23?

## 19. References
- `PROJECT-STATUS.md`
- `docs/architecture/adr-001-js-adapter-integration.md`
- `docs/architecture/adr-002-rust-xdr-conformance.md`
- `docs/architecture/adapter-protocol.md`
- `docs/architecture/cross-sdk-comparison.md`
- `docs/validation/ledger-sample-65695102.md`
- Stellar Protocol CAPs (`stellar/stellar-protocol`): CAP-0015, CAP-0019, CAP-0021, CAP-0027, CAP-0038, CAP-0040, CAP-0046, CAP-0057, CAP-0063, CAP-0067
- Stellar XDR (`stellar/stellar-xdr`): `Stellar-ledger.x`, `Stellar-transaction.x`
