# ADR-003: Historical Protocol Regression and Operation-Level Conformance

## 1. Title
Historical Protocol Regression Corpus and Bounded Operation-Level Cross-SDK Conformance

## 2. Status
**Proposed** (revised following architectural review; Phase 9 implementation is not yet authorized)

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
- Separate wire-level unknown discriminants, SDK decode failures, and valid out-of-scope values rather than collapsing them.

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

## 8. Relevant Historical Protocol Transitions (Research Findings)

### 8.1 Verified Protocol Milestones (Primary Sources & Local SDK Inspection)
*Confirmed facts below distinguish protocol specification from SDK type verification; actual historical ledger samples remain to be retrieved and verified in Phase 9 Unit 1.*

| Protocol / CAP | Primary Source | XDR Types / Fields | Workbench Relevance | Verification Basis |
|---|---|---|---|---|
| Protocol 13: CAP-0015 (Fee Bump), CAP-0019 (Extensible Envelope), CAP-0027 (Muxed Accounts) | https://developers.stellar.org/docs/learn/encyclopedia/network-configuration/protocol-13 , `stellar/stellar-protocol` | `ENVELOPE_TYPE_TX_FEE_BUMP`, `txFeeBumpInnerSuccess`, `txFeeBumpInnerFailed`, `KEY_TYPE_MUXED_ED25519` | Tests inner vs outer transaction results and `MuxedAccount` discriminant handling | Docs + verified in `go-stellar-sdk v0.9.0`, `@stellar/stellar-sdk@17.4.0`, `stellar-xdr 30.0.0` |
| Protocol 18: CAP-0038 (AMMs) | https://github.com/stellar/stellar-protocol/blob/master/core/cap-0038.md | `LIQUIDITY_POOL_DEPOSIT` (22), `LIQUIDITY_POOL_WITHDRAW` (23), `LiquidityPoolEntry` | Tests AMM operation types | Docs + verified in `go-stellar-sdk/xdr.OperationType` |
| Protocol 19: CAP-0021 (Preconditions), CAP-0040 (Signed Payload) | https://github.com/stellar/stellar-protocol/blob/master/core/cap-0021.md , `cap-0040.md` | `PreconditionsV2`, `SIGNER_KEY_TYPE_ED25519_SIGNED_PAYLOAD` | Tests optional precondition and signer unions in envelopes | Docs + verified in `stellar-xdr 30.0.0` |
| Protocol 20: CAP-0046 (Soroban) | https://developers.stellar.org/docs/learn/encyclopedia/network-configuration/protocol-20 | `LedgerCloseMetaV1`, `TransactionMetaV3` (`SorobanTransactionMeta`), `INVOKE_HOST_FUNCTION` (24), `EXTEND_FOOTPRINT_TTL` (25), `RESTORE_FOOTPRINT` (26) | Tests V1 meta and Soroban operation/meta variants | Docs + verified in all 3 local SDKs |
| Protocol 23 ("Whisk"): CAP-0057, CAP-0063, CAP-0067 | https://stellar.org/blog/developers/stellar-protocol-23-whisk , `stellar/stellar-xdr` | `LedgerCloseMetaV2`, `ParallelTxsComponent` (`TransactionPhase::V1`), `TransactionMetaV4` (unified `SEP-41` events) | Tests parallel tx phases and V4 metadata | Docs + verified against Pubnet ledger `65695102` (Protocol 30) |

### 8.2 Passphrase-Free Data Boundary
Inspection of `LedgerCloseMeta` in `go-stellar-sdk v0.9.0` and `stellar-xdr 30.0.0` confirms two distinct, passphrase-free views:
1. **`tx_processing` (application order):** `TransactionHash`, `TransactionResult` (containing `OperationResult[]` for `txSuccess`/`txFailed` and `InnerResultPair` for fee-bump transactions), and `txApplyProcessing` (`TransactionMeta` V0..V4).
2. **`tx_set` (envelope structure):** `TransactionSet` (V0) and `GeneralizedTransactionSet` (V1/V2) holding `TransactionEnvelope`s (`ENVELOPE_TYPE_TX_V0`, `ENVELOPE_TYPE_TX`, `ENVELOPE_TYPE_TX_FEE_BUMP`), `operations[]` (`OperationType` 0..26, `sourceAccount` `MuxedAccount` discriminant).

Without `network_passphrase`, `tx_set` envelopes cannot be hash-matched to `tx_processing` results. Therefore, operation-level projection must keep `tx_processing` summaries and `tx_set` structural summaries separate.

## 9. Options Considered

1. **Option 1: Mutate `LedgerSemanticProjection` v1 in place.**
   - *Rejected:* Breaks `DisallowUnknownFields()`, invalidates all Phase 7/8 `CanonicalProjectionHash` digests, and breaks v1 bundle/report reproducibility.
2. **Option 2: Replace v1 with a single monolithic `LedgerSemanticProjection` v2.**
   - *Rejected:* Forces all existing ledger-only assertions and workflows to migrate simultaneously and couples header regressions to operation-level schema churn.
3. **Option 3 (Recommended): Freeze `LedgerSemanticProjection` v1 and add an opt-in `decode_ledger_operations` operation emitting `OperationSemanticProjection` v1 (`Option D` bounded summary).**
   - *Accepted design:* Existing `decode_ledger_meta` + `LedgerSemanticProjection` v1 remains 100% unchanged; operation-level runs and comparisons opt into `decode_ledger_operations` with `OperationSemanticProjection` v1 (`projection_version: "ops-1"`).

## 10. Decision and Rationale
Adopt **Option 3** with **Bounded Operation & Result Summary Scope (`Option D`)**:
- Extend `schemas/adapter-request.schema.json` `operation` enum to `["decode_ledger_meta", "decode_ledger_operations"]` (preserving `schema_version: "1"` compatibility and keeping `decode_ledger_meta` as the default).
- Preserve `AdapterSpec.Operations` allowlist checks in `internal/adapter.NewProductionRegistry`.
- Require an explicit, versioned, exhaustive canonical enum mapping table for `OperationType` (`0..26`) and `OperationResultCode` / `OperationResultTr` before adapter implementation.

### 10.1 Projection Guarantees
When `decode_ledger_operations` completes within limits, `OperationSemanticProjection` (`projection_version: "ops-1"`) provides bounded cross-SDK parity for:
- Transaction processing summaries (in `tx_processing` order).
- Transaction result codes (`tx_result_code`).
- Fee-bump indicators (`is_fee_bump`).
- Transaction metadata version indicators (`tx_meta_version`: `0..4`).
- Complete per-transaction operation result-code summaries (`op_result_codes[]`).
- Operation metadata counts (`op_meta_count`).
- Transaction-set envelope summaries (`envelope_count`, `envelope_type_counts`).
- Operation-type histograms (`op_type_counts`, sorted map of canonical `OperationType` names).
- Muxed-source counts (`muxed_source_count`).

### 10.2 Explicit Limitations
This projection **does NOT establish**:
- Per-transaction envelope-to-result correlation (requires `network_passphrase`).
- Per-operation identity-to-result attribution.
- Full `MuxedAccount` value parity (only discriminant counting is projected).
- Full `TransactionMeta` semantic parity (only metadata version and operation-meta count are projected; `LedgerEntryChange`, `ContractEvent`, and `SCVal` trees are outside scope).

Comparisons using `OperationSemanticProjection` detect **projected-field disagreements**, not complete operation-level semantic agreement.

## 11. Resource and Output Limits
- **No silent per-transaction operation truncation:** For every included transaction, `op_result_codes[]` **must** preserve the transaction's complete operation result-code list (subject to the Stellar protocol's maximum operations per transaction, `100`).
- **Dedicated projection output budget:** Define a dedicated serialized-output budget for `OperationSemanticProjection` (e.g., `MaxOperationProjectionBytes`, distinct from `MaxManifestBytes` and distinct from raw `ProcessRunner` `max_output_bytes`), alongside a bounded transaction-count cap (e.g., `MaxProjectedOperationTxs = 256`).
- **Explicit incomplete / limit-exceeded outcome:** If a ledger exceeds the transaction cap or the serialized `OperationSemanticProjection` exceeds `MaxOperationProjectionBytes`, the adapter **must not** emit partial `op_result_codes[]` or silently truncate and report success. Instead, it must return `semantic_projection: null` with a structured limit-exceeded diagnostic (or explicit `incomplete` status), causing the worker/comparison to report `inconclusive` or `failed` — **never** `match` or `pass` based on partial data.

## 12. Error Semantics
Adapters and the worker must distinguish three separate failure categories rather than collapsing them into one generic unsupported-operation error:
1. **`unknown_discriminant`:** A wire XDR enum discriminant is unrecognized (e.g., an unknown `OperationType` or `OperationResultCode` integer not in the pinned XDR definition).
2. **`sdk_decode_failure`:** The SDK fails to decode the enclosing XDR structure (malformed bytes, truncated payload, depth/length limit exceeded, or internal XDR parse failure -> `decode.status: "invalid_input"`).
3. **`out_of_projection_scope`:** A valid, SDK-recognized operation, envelope, or metadata variant is outside `OperationSemanticProjection` v1's declared scope (e.g., a future `TransactionMetaV5` or unsupported `LedgerCloseMeta` outer variant -> `decode.status: "unsupported_type"` or explicit scope diagnostic).

## 13. Historical Fixture Provenance Requirements
AWS Public Blockchain archives are a **candidate upstream source**, not a pre-verified fixture inventory. Before any historical fixture is added to the Phase 9 corpus, it must be independently retrieved, extracted, decoded by all three pinned SDKs, and documented with:
1. **Network** (e.g., `pubnet`).
2. **Ledger sequence** and **Protocol version**.
3. **Expected `LedgerCloseMeta` variant** and **Expected `TransactionMeta` variant(s)**.
4. **Targeted protocol feature actually present** (verified via explicit assertions proving the feature exists in the ledger, not merely inferred from the protocol version label).
5. **Exact source object locator** (URL/bucket key).
6. **Reproducible retrieval and extraction commands** (e.g., `curl`, `zstd`, `tools/extract-ledger-meta`).
7. **Extracted byte length** and **SHA-256 checksum**.
8. **Licensing and redistribution assessment** (confirming raw multi-megabyte XDR binaries remain outside Git).

## 14. Backward Compatibility, Security, and Reproducibility
- **Frozen v1:** `LedgerSemanticProjection` v1 (`projection_version: "1"`) is untouched; `CanonicalProjectionHash` for v1 is unchanged.
- **Evidence & Report Compatibility:** Existing Phase 6/7/8 v1 evidence bundles (`manifest.json` + `semantic-projection.json`) and v1.0.0/v2.0.0 comparison reports remain 100% verifiable without modification.
- **Security:** `rust-xdr` continues enforcing `Limits { depth: 500, len }`; `go-ingest` uses `xdr.SafeUnmarshal`; `js-xdr` enforces `max_input_bytes` and `TimeoutMs`; `ProcessRunner` retains `0700`/`0400` per-run staging and stripped env; `reportsafety.ValidateValue` runs before any persistence.

## 15. Consequences
- **Positive:** Adds bounded operation-level cross-SDK parity without breaking v1, smuggling `network_passphrase`, or risking unbounded XDR tree canonicalization.
- **Costs / Limitations:** Requires maintaining a versioned canonical enum mapping table across Go/JS/Rust and retrieving/verifying concrete historical Pubnet samples in Phase 9 Unit 1.

## 16. Phase 9 Implementation Boundaries (Candidate Units)
1. **Unit 0:** Accept ADR-003 and create Phase 9 feature branch.
2. **Unit 1:** Historical fixture inventory & verification (retrieve, extract, and verify concrete Pubnet samples for Protocols 13, 18/19, 20, 23+ across all 3 SDKs).
3. **Unit 2:** `OperationSemanticProjection` v1 contract, exhaustive canonical enum mapping table, schema, `MaxOperationProjectionBytes` budget, and `adapter-request.schema.json` `operation` extension.
4. **Unit 3:** Go adapter (`go-ingest`) `decode_ledger_operations` + tests.
5. **Unit 4:** JavaScript adapter (`js-xdr`) `decode_ledger_operations` + tests.
6. **Unit 5:** Rust adapter (`rust-xdr`) `decode_ledger_operations` + tests.
7. **Unit 6:** Multi-way operation-level comparison & worker `--operation` integration.
8. **Unit 7:** Authentic historical multi-protocol parity verification.
9. **Unit 8:** CI, documentation, clean-clone verification, and `PROJECT-STATUS.md`.

## 17. Acceptance Criteria for ADR-003 and Phase 9 Readiness
ADR-003 requires:
1. A versioned, exhaustive canonical enum mapping table (`OperationType`, `OperationResultCode`).
2. Cross-SDK tests verifying canonical enum mappings across Go, JS, and Rust.
3. Explicit projection guarantees and limitations (Sections 10.1–10.2) preserved in documentation and report limitations.
4. A concrete, reproducible historical fixture inventory meeting all provenance criteria in Section 13.
5. Evidence that all three pinned SDKs decode every selected historical fixture.
6. Tests for output limits (`MaxOperationProjectionBytes`, complete `op_result_codes[]` per tx) and incomplete-result behavior (never reporting `match`/`pass` on partial data).
7. Tests for all three distinct error categories (`unknown_discriminant`, `sdk_decode_failure`, `out_of_projection_scope`).
8. Regression tests proving existing v1 evidence bundles and v1.0.0/v2.0.0 comparison reports remain verifiable unchanged.

## 18. Open Questions
1. What exact byte ceiling should `MaxOperationProjectionBytes` enforce (e.g., `512 KiB` vs `1 MiB`) so `OperationSemanticProjection` + comparison reports stay comfortably within `MaxManifestBytes`?
2. Which exact historical Pubnet ledger sequences (verified via `tools/extract-ledger-meta` and Horizon/archive cross-checks) should be selected in Phase 9 Unit 1 for Protocols 13, 18/19, and 20?

## 19. References
- `PROJECT-STATUS.md`
- `docs/architecture/adr-001-js-adapter-integration.md`
- `docs/architecture/adr-002-rust-xdr-conformance.md`
- `docs/architecture/adapter-protocol.md`
- `docs/architecture/cross-sdk-comparison.md`
- `docs/validation/ledger-sample-65695102.md`
- Stellar Protocol CAPs (`stellar/stellar-protocol`): CAP-0015, CAP-0019, CAP-0021, CAP-0027, CAP-0038, CAP-0040, CAP-0046, CAP-0057, CAP-0063, CAP-0067
- Stellar XDR (`stellar/stellar-xdr`): `Stellar-ledger.x`, `Stellar-transaction.x`
