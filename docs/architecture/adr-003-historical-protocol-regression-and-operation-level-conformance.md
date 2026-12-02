# ADR-003: Historical Protocol Regression and Operation-Level Conformance

## 1. Title
Historical Protocol Regression Corpus and Bounded Operation-Level Cross-SDK Conformance

## 2. Status
**Proposed** (pending architectural review; Phase 9 implementation is not yet authorized)

## 3. Date
2026-12-02

## 4. Context
Phase 8 (`39cb8a36f45d53ee0ee7140e479a688a4ed7c0b2` on `main`) established three independent Stellar XDR adapters — `go-ingest` (`github.com/stellar/go-stellar-sdk v0.9.0`), `js-xdr` (`@stellar/stellar-sdk@17.4.0` on Node.js `24.21.0`), and `rust-xdr` (`stellar-xdr = "=30.0.0"` on `rustc 1.97.1`) — all emitting `LedgerSemanticProjection` v1 under Adapter Process Protocol v1 and verified via multi-way comparison (`schemas/comparison-report-v2.schema.json`, `2.0.0`).

Currently, `LedgerSemanticProjection` v1 only projects ledger-header metadata (`sequence`, `protocol_version`, `close_time_unix`, `ledger_hash`, `previous_ledger_hash`) and transaction-level summary counts/hashes (`total`, `successful`, `failed`, ordered `hashes` capped at `256`, `hashes_truncated`). It does not inspect operations, operation results, `TransactionMeta` variants, or historical protocol transitions across earlier `LedgerCloseMeta` eras.

## 5. Problem Statement
Three independent SDKs can agree completely on ledger headers and transaction hashes while disagreeing on:
1. Operation types, `MuxedAccount` representations, or optional/union fields inside `TransactionEnvelope`s.
2. Per-operation `OperationResult` codes inside `tx_processing` (including `txFeeBumpInnerSuccess` / `txFeeBumpInnerFailed` inner results).
3. `TransactionMeta` union arms (`V0`..`V4`) and Soroban/unified-event metadata presence.
4. Historical `LedgerCloseMeta` structures from earlier Stellar protocol versions (e.g., Protocol 10–13 `LedgerCloseMetaV0`, Protocol 18 AMMs, Protocol 19 preconditions, Protocol 20 Soroban `LedgerCloseMetaV1`, Protocol 23 `LedgerCloseMetaV2` parallel phases).

At the same time, Protocol v1 (`schemas/adapter-request.schema.json`) intentionally does **not** supply a `network_passphrase`, which prevents computing `TransactionEnvelope` hashes to correlate `tx_set` envelopes with `tx_processing` entries when their ordering differs. Phase 9 must therefore define an operation-level scope that is **actually computable from the existing `LedgerCloseMeta` input** without violating existing trust boundaries or breaking `LedgerSemanticProjection` v1.

## 6. Goals
- Extend cross-SDK conformance to a bounded, deterministic operation-level projection (`Option D`) computable directly from `LedgerCloseMeta` without requiring a `network_passphrase`.
- Establish a reproducible historical protocol regression corpus spanning key Stellar protocol transitions (V0, V1, V2; classic, fee-bump, AMM, preconditions, Soroban, and parallel execution).
- Preserve `LedgerSemanticProjection` v1 (`projection_version: "1"`) and all Phase 6/7/8 evidence bundles and v1/v2 comparison reports unchanged and verifiable.
- Preserve independent adapter implementation across Go, JavaScript, and Rust with zero shared decoding logic.
- Distinguish genuine semantic disagreements from SDK decode failures, unsupported protocol/operation types, and invalid inputs.

## 7. Non-Goals
- **No `network_passphrase` / envelope-hash correlation in Protocol v1:** Matching individual `tx_set` envelopes to `tx_processing` results by transaction hash is out of scope unless a future Protocol v2 adds an explicit `network_passphrase` field.
- **No full operation-body or ledger-entry-change projection:** Projecting arbitrary Soroban host-function arguments, `LedgerEntryChange` blobs, or full `SCVal` trees is excluded to avoid unbounded output growth and premature canonicalization coupling.
- **No SCP consensus replay, Horizon/RPC indexing, or committing multi-megabyte binary XDR captures to Git.**
- **No replacement of `ProcessRunner`'s subprocess isolation model.**

## 8. Existing Architecture
- **Worker (`cmd/workbench-worker`):** Validates corpus manifests (`reportsafety.ValidateJSON` + `corpus.ValidateManifestBytes`), verifies local XDR inputs (`localfile.Store` with `os.Root`), runs allowlisted adapters via `ProcessRunner`, evaluates assertions (`internal/assertion`), writes immutable `O_EXCL` `0400` bundles (`internal/evidence`), and compares projections (`CompareProjectionsMulti`, `WriteComparisonReportV2`).
- **Protocol v1 (`schemas/adapter-request.schema.json`, `schemas/adapter-result.schema.json`):** Currently restricts `operation` to `["decode_ledger_meta"]` and `input_format` to `["LedgerCloseMeta"]`, with `semantic_projection` typed as `["object", "null"]`.
- **Projection v1 (`internal/adapter/projection.go`):** Enforces `DisallowUnknownFields()` and `projection_version == "1"`.
- **Evidence & Report Verifiers:** `VerifyBundle` checks `manifest.json` schema and artifact SHA-256 digests; `VerifyComparisonReport` dispatches on `schema_version` (`1.0.0` vs `2.0.0`).

## 9. Research Findings

### 9.1 Stellar Protocol & XDR Evolution (Primary Sources)
| Protocol / CAP | Primary Source | XDR Types / Fields | Workbench Relevance | Verification Basis |
|---|---|---|---|---|
| Protocol 13: CAP-0015 (Fee Bump), CAP-0019 (Extensible Envelope), CAP-0027 (Muxed Accounts) | https://developers.stellar.org/docs/learn/encyclopedia/network-configuration/protocol-13 (and `stellar/stellar-protocol`) | `ENVELOPE_TYPE_TX_FEE_BUMP`, `txFeeBumpInnerSuccess`, `txFeeBumpInnerFailed`, `KEY_TYPE_MUXED_ED25519` | Tests inner vs outer transaction results and `MuxedAccount` decoding | Docs + verified in `go-stellar-sdk v0.9.0`, `@stellar/stellar-sdk@17.4.0`, `stellar-xdr 30.0.0` |
| Protocol 18: CAP-0038 (AMMs) | https://github.com/stellar/stellar-protocol/blob/master/core/cap-0038.md | `LIQUIDITY_POOL_DEPOSIT` (22), `LIQUIDITY_POOL_WITHDRAW` (23), `LiquidityPoolEntry` | Tests AMM operation types and pool asset unions | Docs + verified in `go-stellar-sdk/xdr.OperationType` |
| Protocol 19: CAP-0021 (Preconditions), CAP-0040 (Signed Payload) | https://github.com/stellar/stellar-protocol/blob/master/core/cap-0021.md , `cap-0040.md` | `PreconditionsV2`, `SIGNER_KEY_TYPE_ED25519_SIGNED_PAYLOAD` | Tests optional precondition bounds and signer unions in envelopes | Docs + verified in `stellar-xdr 30.0.0` |
| Protocol 20: CAP-0046 (Soroban) | https://developers.stellar.org/docs/learn/encyclopedia/network-configuration/protocol-20 | `LedgerCloseMetaV1`, `TransactionMetaV3` (`SorobanTransactionMeta`), `INVOKE_HOST_FUNCTION` (24), `EXTEND_FOOTPRINT_TTL` (25), `RESTORE_FOOTPRINT` (26) | Tests V1 meta and Soroban operation/meta variants | Docs + verified in all 3 local SDKs |
| Protocol 23 ("Whisk"): CAP-0057, CAP-0063, CAP-0067 | https://stellar.org/blog/developers/stellar-protocol-23-whisk , `stellar/stellar-xdr` | `LedgerCloseMetaV2`, `ParallelTxsComponent` (`TransactionPhase::V1`), `TransactionMetaV4` (unified `SEP-41` events) | Tests parallel tx phases and V4 metadata | Docs + verified against Pubnet ledger `65695102` (Protocol 30) |

### 9.2 Operation-Level Data Available Without Network Passphrase
Inspection of `LedgerCloseMeta` in `go-stellar-sdk v0.9.0` and `stellar-xdr 30.0.0` confirms two distinct, passphrase-free views:
1. **`tx_processing` (processing order):** Each entry provides `TransactionHash`, `TransactionResult` (containing `OperationResult[]` for `txSuccess`/`txFailed` and `InnerResultPair` for fee-bump transactions), and `txApplyProcessing` (`TransactionMeta` V0..V4 with `operations` / `v1` / `v2` / `v3` / `v4`).
2. **`tx_set` (envelope structure):** `TransactionSet` (V0) and `GeneralizedTransactionSet` (V1/V2) contain `TransactionEnvelope`s (`ENVELOPE_TYPE_TX_V0`, `ENVELOPE_TYPE_TX`, `ENVELOPE_TYPE_TX_FEE_BUMP`), each holding `operations[]` (`OperationType` 0..26, `sourceAccount` `MuxedAccount` discriminant, and operation body).

Without `network_passphrase`, `tx_set` envelopes cannot be hash-matched to `tx_processing` results when core reorders transactions. Therefore, operation-level projection must keep `tx_processing` result/meta lists and `tx_set` structural/operation summaries separate rather than fabricating a 1:1 join.

## 10. Historical Protocol Requirements
Phase 9 must test historical transitions that genuinely exercise decoder differences:
- Pre-Protocol 13 `LedgerCloseMetaV0` with `ENVELOPE_TYPE_TX_V0`.
- Protocol 13 `ENVELOPE_TYPE_TX_FEE_BUMP` + `MuxedAccount` (`Med25519`) + `txFeeBumpInnerSuccess`/`Failed`.
- Protocol 18/19 AMM operations and `PreconditionsV2`.
- Protocol 20 `LedgerCloseMetaV1` + `TransactionMetaV3` + Soroban operations (24–26).
- Protocol 23+ `LedgerCloseMetaV2` + `ParallelTxsComponent` + `TransactionMetaV4` (extending ledger `65695102`).

## 11. Operation-Level Conformance Scope
Four scope levels were evaluated:
- **A (Operation structure only):** Misses `OperationResult` and `TransactionMeta` decoding bugs.
- **B (Operation structure + results):** Misses `TransactionMeta` V0..V4 union decoding divergences.
- **C (Full structure + full results + full ledger-entry metadata):** Unbounded size (>10 MiB for busy ledgers), brittle canonicalization across `SCVal`/entry trees, and impossible to join envelopes to results without `network_passphrase`.
- **D (Recommended — Bounded Operation & Result Summary):**
  - `tx_processing` bounded array (up to `MaxProjectedTxHashes = 256` txs, with `txs_truncated` boolean): `tx_hash`, `result_code`, `is_fee_bump`, `tx_meta_version` (`0..4`), `op_result_codes[]` (bounded per-tx), `op_meta_count`.
  - `tx_set_summary`: `envelope_count`, `envelope_type_counts` (`v0`, `v1`, `fee_bump`), `op_type_counts` (sorted map of `OperationType` name -> count), `muxed_source_count`.

Option D captures envelope, operation-type, `MuxedAccount`, `OperationResult`, and `TransactionMeta` version parity within strict size bounds and without needing `network_passphrase`.

## 12. Architectural Options Considered
1. **Option 1: Mutate `LedgerSemanticProjection` v1 in place.**
   - *Rejected:* Breaks `DisallowUnknownFields()`, invalidates all Phase 7/8 `CanonicalProjectionHash` values, and breaks v1 report reproducibility.
2. **Option 2: Replace v1 with a single monolithic `LedgerSemanticProjection` v2.**
   - *Rejected:* Forces all existing ledger-only assertions and workflows to migrate simultaneously and couples ledger-header regressions to operation-level schema churn.
3. **Option 3 (Recommended): Freeze `LedgerSemanticProjection` v1 and add an opt-in `decode_ledger_operations` operation emitting `OperationSemanticProjection` v1 (or `projection_version: "2"` opt-in).**
   - *Accepted design:* Existing `decode_ledger_meta` + `LedgerSemanticProjection` v1 remains 100% unchanged; new operation-level runs and comparisons opt into `decode_ledger_operations` with `OperationSemanticProjection` v1 (`projection_version: "ops-1"` or `schemas/operation-projection-v1.schema.json`).

## 13. Detailed Decision
Adopt **Option D (Bounded Operation & Result Summary)** via **Option 3 (Opt-in `decode_ledger_operations` / `OperationSemanticProjection` v1)**:
- Extend `schemas/adapter-request.schema.json` `operation` enum from `["decode_ledger_meta"]` to `["decode_ledger_meta", "decode_ledger_operations"]` (preserving `schema_version: "1"` backward compatibility for all existing `decode_ledger_meta` requests).
- Keep `workbench-worker run` and `workbench-worker compare` defaulting to `decode_ledger_meta` (`LedgerSemanticProjection` v1), and add an explicit flag (e.g., `--operation decode_ledger_operations` or `--level operations`) to exercise operation-level conformance.
- Preserve `AdapterSpec.Operations` allowlist checks in `internal/adapter.NewProductionRegistry`.

## 14. Projection Versioning
- `LedgerSemanticProjection` (`projection_version: "1"`) is **frozen**.
- `OperationSemanticProjection` uses a distinct `projection_version: "ops-1"` (and `CanonicalOperationProjectionHash`) validated by a dedicated strict parser in `internal/adapter`.
- Old v1 evidence bundles (`manifest.json` + `semantic-projection.json`) remain 100% verifiable by `evidence.VerifyBundle` without modification.

## 15. Schema and Report Compatibility
- `schemas/comparison-report.schema.json` (`1.0.0`) and `schemas/comparison-report-v2.schema.json` (`2.0.0`) already store `field_comparisons` as `{path, status, values}` and `runs` with `projection_sha256`.
- Multi-way comparison v2.0.0 can compare `OperationSemanticProjection` fields using the exact same adapter-neutral `{path, status, values}` and `Discrepancy` model (optionally recording `operation` in `limitations` or a backward-compatible v2.1.0 metadata field if needed).
- `VerifyComparisonReport` continues dispatching on `schema_version` (`1.0.0` vs `2.0.0`) with zero changes to existing v1/v2 verification semantics.

## 16. Historical Fixture Strategy
- **No large binary XDR captures in Git:** Only corpus manifests (`schemas/corpus-manifest.schema.json`), provenance docs (`docs/validation/`), and deterministic extraction/verification instructions are committed.
- **Authentic historical samples:** Retrieved reproducibly from AWS Open Data Registry (`aws-public-blockchain` Pubnet archives) via `tools/extract-ledger-meta` (extended if needed for historical `LedgerCloseMetaV0`/`V1` batches) with exact `sha256` and `byte_length` verification.
- **Supplementary synthetic edge fixtures:** Small (<10 KiB) synthetic fixtures in Go/JS/Rust unit tests for unknown `OperationType` discriminants, `txFeeBumpInnerFailed`, and truncation boundaries (`256`/`257`).

## 17. Three-Adapter Implementation Strategy
Each adapter (`go-ingest`, `js-xdr`, `rust-xdr`) implements `decode_ledger_operations` independently using its own pinned SDK (`go-stellar-sdk v0.9.0`, `@stellar/stellar-sdk@17.4.0`, `stellar-xdr 30.0.0`):
- **Canonical enum naming:** Normalize `OperationType` and `OperationResultCode` to canonical XDR enum names (e.g., `PAYMENT`, `INVOKE_HOST_FUNCTION`, `opINNER`, `PAYMENT_SUCCESS`) rather than language-specific Go/JS/Rust identifier casing.
- **Integer safety:** Range-check all counts and timestamps before JSON serialization (avoiding JS `Number.MAX_SAFE_INTEGER` precision loss).
- **Ordering:** Never sort `tx_processing` entries or `op_result_codes`; only `op_type_counts` (a histogram map) uses deterministic sorted keys.

## 18. Error and Disagreement Semantics
Preserve strict separation between operational failures and semantic disagreements:
1. **Genuine semantic disagreement:** All required adapters return `execution.status: "completed"`, `decode.status: "success"`, and valid `OperationSemanticProjection`, but field values differ (`status: "mismatch"`).
2. **SDK decoding failure:** `decode.status: "invalid_input"` (`exit_code: 3`) -> `status: "failed"`.
3. **Unsupported protocol version / outer variant:** `decode.status: "unsupported_protocol"` or `"unsupported_type"` -> `status: "failed"` (never silently ignored).
4. **Unsupported operation type (unknown enum discriminant):** Classified as `unsupported_type` or recorded deterministically if SDK allows raw discriminant inspection.
5. **Missing source data:** `semantic_projection: null` with `execution.status: "completed"` -> `status: "inconclusive"`.
6. **Projection-version incompatibility:** Worker rejects mismatched `projection_version` before comparison -> `status: "failed"`.
7. **Invalid or corrupted fixture:** `localfile.Store` SHA-256/byte-length check fails before adapter launch (`exit_code: 2`).

## 19. Security Considerations
- **Decoder resource exhaustion:** `rust-xdr` enforces `Limits { depth: 500, len }`; `go-ingest` uses `xdr.SafeUnmarshal`; `js-xdr` enforces bounded input buffer (`max_input_bytes`) and `ProcessRunner` timeout (`TimeoutMs`).
- **Output bounding:** Capping `tx_processing` projection at `256` txs and bounding `op_result_codes` prevents exceeding `max_output_bytes` (10 MiB) or `MaxManifestBytes` (1 MiB).
- **Sensitive content:** `reportsafety.ValidateValue` and `ValidateJSON` run before persistence; no raw XDR bytes or local paths appear in diagnostics.
- **No privilege/boundary changes:** `ProcessRunner` remains direct `exec.CommandContext` with stripped env and `0700`/`0400` per-run staging.

## 20. Performance Considerations
- Decoding `OperationResult` and `tx_set` operation histograms adds negligible overhead over `LedgerCloseMeta` unmarshaling (already performed in Phase 8).
- Bounding projected transactions to `256` keeps JSON serialization, `CanonicalProjectionHash`, and `WriteComparisonReportV2` sub-second per ledger.

## 21. Testing and Verification Strategy
- **Unit tests per adapter (Go, JS, Rust):** V0/V1/V2 envelopes, fee-bump inner results, `MuxedAccount`, `TransactionMeta` V0..V4, unknown enum discriminants, truncation at `256`/`257`, and malformed/trailing JSON.
- **Multi-way comparison tests (`cmd/workbench-worker`):** Three-way `decode_ledger_operations` parity, deliberate operation-result mismatch detection, and backward compatibility of `decode_ledger_meta` (`LedgerSemanticProjection` v1).
- **Authentic historical verification:** Run 3-way `decode_ledger_operations` against authentic Protocol 13/18/20/23+ samples (including ledger `65695102`) outside Git.

## 22. Documentation Requirements
- Update `docs/architecture/adapter-protocol.md`, `docs/architecture/cross-sdk-comparison.md`, `docs/architecture/adapter-compatibility.md`, `README.md`, `ARCHITECTURE.md`, and `PROJECT-STATUS.md` as Phase 9 units are implemented.

## 23. Migration and Compatibility
- Zero breaking changes to Phase 6/7/8 CLI invocations, `LedgerSemanticProjection` v1, `evidence-bundle.schema.json` (`1.0.0`), `comparison-report.schema.json` (`1.0.0`), or `comparison-report-v2.schema.json` (`2.0.0`).

## 24. Risks and Mitigations
- **Risk:** SDKs use different string names for `OperationType` or `OperationResultCode` enums.
  - *Mitigation:* Define an explicit canonical enum-name table in ADR-003/Phase 9 Unit 2 before adapter implementation.
- **Risk:** `js-xdr` or `rust-xdr` fails on an older historical `LedgerCloseMetaV0` feature (e.g., legacy `TransactionMetaV0`).
  - *Mitigation:* Validate authentic historical samples across all 3 SDKs in a dedicated Phase 9 research/inventory unit before building assertions around them.

## 25. Rejected Alternatives
- Mutating `LedgerSemanticProjection` v1 in place (breaks hashing & backward compatibility).
- Requiring `network_passphrase` in Protocol v1 (breaks existing no-passphrase adapter boundary).
- Sharing one XDR decoder across adapters (violates independent multi-SDK verification).

## 26. Acceptance Criteria
ADR-003 may be moved from **Proposed** to **Accepted** only after architectural review confirms:
1. Option D (`tx_processing` + `tx_set_summary`, no passphrase) and Option 3 (opt-in `decode_ledger_operations`) are approved.
2. Canonical enum naming conventions for `OperationType` and `OperationResultCode` are agreed.
3. Historical sample provenance list (Protocols 13, 18/19, 20, 23+) is approved.

## 27. Phase 9 Implementation Boundaries (Candidate Units)
1. **Unit 0:** Accept ADR-003 and create Phase 9 feature branch.
2. **Unit 1:** Historical ledger sample inventory & `tools/extract-ledger-meta` verification (Protocols 13, 18, 20, 23+).
3. **Unit 2:** `OperationSemanticProjection` v1 contract, canonical enum table, schema, and `adapter-request.schema.json` `operation` extension.
4. **Unit 3:** Go adapter (`go-ingest`) `decode_ledger_operations` implementation & tests.
5. **Unit 4:** JavaScript adapter (`js-xdr`) `decode_ledger_operations` implementation & tests.
6. **Unit 5:** Rust adapter (`rust-xdr`) `decode_ledger_operations` implementation & tests.
7. **Unit 6:** Multi-way operation-level comparison & worker `--operation` integration.
8. **Unit 7:** Authentic historical multi-protocol parity verification (including ledger `65695102`).
9. **Unit 8:** CI, documentation, clean-clone verification, and `PROJECT-STATUS.md`.

## 28. Open Questions
1. Should `decode_ledger_operations` limit `op_result_codes` per transaction (e.g., max 100, matching Stellar's max ops/tx) or cap total projected operations per ledger?
2. Which specific historical Pubnet ledger sequences should serve as the canonical Protocol 13, 18, and 20 reference samples?

## 29. References
- `PROJECT-STATUS.md`
- `docs/architecture/adr-001-js-adapter-integration.md`
- `docs/architecture/adr-002-rust-xdr-conformance.md`
- `docs/architecture/adapter-protocol.md`
- `docs/architecture/cross-sdk-comparison.md`
- `docs/validation/ledger-sample-65695102.md`
- Stellar Protocol CAPs (`stellar/stellar-protocol`): CAP-0015, CAP-0019, CAP-0021, CAP-0027, CAP-0038, CAP-0040, CAP-0046, CAP-0057, CAP-0063, CAP-0067
- Stellar XDR (`stellar/stellar-xdr`): `Stellar-ledger.x`, `Stellar-transaction.x`
