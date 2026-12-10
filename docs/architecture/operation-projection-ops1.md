# `OperationSemanticProjection` (`ops-1`) Contract & Empirical Resource Budget

This document specifies the `ops-1` operation-level semantic projection (`internal/adapter/op_projection.go`, `internal/adapter/op_enums.go`, `schemas/operation-semantic-projection.schema.json`) and records the mandatory Phase 9 Unit 2 empirical size measurements.

## 1. Contract Summary (`ops-1`)

- **Opt-in Protocol v1 Request:** `schemas/adapter-request.schema.json` (`schema_version: "1"`) extends `operation` to `["decode_ledger_meta", "decode_ledger_operations"]`, keeping `decode_ledger_meta` as the default and preserving `LedgerSemanticProjection` v1 unchanged.
- **Top-Level Fields (`additionalProperties: false`):**
  - `projection_version`: `"ops-1"` (`const`)
  - `xdr_type`: `"LedgerCloseMeta"` (`const`)
  - `outer_variant`: `0`, `1`, or `2` (`int32`)
  - `ledger`: `{ sequence, protocol_version, close_time_unix, ledger_hash, previous_ledger_hash }`
  - `tx_set_summary`: `{ envelope_count, envelope_type_counts: { tx_v0, tx, fee_bump }, op_type_counts: map<OperationType, uint32>, muxed_source_count }` — summarizes the **complete** transaction set; envelope counting must not silently truncate and must remain representable by the contract's `uint32` fields (`0..=4294967295`).
  - `tx_processing`: ordered array (in `tx_processing` application order, `<= 32` entries; the 32-entry limit applies **only** to `tx_processing`, not `tx_set_summary`) of `{ tx_hash, tx_result_code, has_inner_result, inner_tx_result_code, tx_meta_version, op_meta_count, op_result_codes[] }`.
- **Nullability, Empty Arrays, and Canonical Hashing:**
  - `inner_tx_result_code` is nullable (`string | null`): non-null iff `has_inner_result == true` (`txFEE_BUMP_INNER_SUCCESS` or `txFEE_BUMP_INNER_FAILED`); `null` otherwise.
  - `tx_processing` and `op_result_codes` must be JSON arrays (`[]` when empty, never `null`); `op_type_counts` must be a JSON object (`{}` when empty).
  - `CanonicalOperationProjectionJSON` serializes compact JSON with sorted map keys and deterministic `tx_processing` / `op_result_codes` ordering; `CanonicalOperationProjectionHash` computes its SHA-256 hex digest.

## 2. Exhaustive Canonical Enum Mappings

Derived directly from `github.com/stellar/go-stellar-sdk@v0.9.0` (`xdr/xdr_generated.go`), `@stellar/stellar-sdk@17.4.0`, and `stellar-xdr@30.0.0`:
- **`OperationType` (`0..26`, 27 values):** Mapped 1:1 to canonical `UPPER_SNAKE_CASE` strings (`CREATE_ACCOUNT` .. `RESTORE_FOOTPRINT`).
- **`OperationResultCode` (`-6..0`, 7 values):** `opINNER` (`0`), `opBAD_AUTH` (`-1`), `opNO_ACCOUNT` (`-2`), `opNOT_SUPPORTED` (`-3`), `opTOO_MANY_SUBENTRIES` (`-4`), `opEXCEEDED_WORK_LIMIT` (`-5`), `opTOO_MANY_SPONSORING` (`-6`).
- **`OperationResultTr` (`0..26`, 27 arms):** Each `opINNER` entry formats deterministically as `"opINNER:<CANONICAL_RESULT_TR>:<int32_inner_code>"` (e.g., `"opINNER:PAYMENT_RESULT:0"`).
- **`TransactionResultCode` (`-18..1`, 20 values):** Mapped 1:1 to canonical `tx*` names (`txFEE_BUMP_INNER_SUCCESS` .. `txFROZEN_KEY_ACCESSED`).
- Unknown discriminants return deterministic validation errors and are never silently coerced.

## 3. Empirical Resource Budget Measurements & Calibrated Ceilings

Measured in `internal/evidence/op_budget_test.go` (`TestOperationBudgetMeasurements`) using `CanonicalOperationProjectionJSON` (`json.Marshal` + `MaxOperationProjectionBytes` check) and `buildFaithfulOpsComparisonReportV2` (`json.MarshalIndent` + trailing `\n` + `evidence.DecodeAndValidateComparisonReportV2` against `schemas/comparison-report-v2.schema.json`, covering **all** `ops-1` leaves: top-level, `ledger`, `tx_set_summary`, all `27` `op_type_counts`, all `6` `tx_processing[i]` fields, and all `op_result_codes[j]`):

> **Methodology Note:** At Unit 2 measurement time, `buildFaithfulOpsComparisonReportV2` modeled the `ComparisonReportV2` contract using production `DisagreementGroup`, `Detail`, `json.MarshalIndent`, `\n`, and `DecodeAndValidateComparisonReportV2` schema validation. Production multi-way `ops-1` comparison (`evidence.CompareOperationProjectionsMulti`) and `comparison_context` enforcement were subsequently implemented in Unit 6.

| Scenario | Txs | Ops | Projection (B) | Adapters | Compared Leaves | Discrepancies | `ComparisonReportV2` (B) | Schema Valid & `<= 1 MiB`? |
|---|---|---|---|---|---|---|---|---|
| `1_small_valid_1tx_1op` | `1` | `1` | `766` | — | — | — | — | — |
| `2_typical_valid_10tx_2op` | `10` | `20` | `3,253` | — | — | — | — | — |
| `3_max_tx_count_32tx_1op` | `32` | `32` | `8,395` | — | — | — | — | — |
| `4_max_total_ops_20tx_10op_200` | `20` | `200` | `10,324` | — | — | — | — | — |
| `5_longest_enum_20tx_10op_long` | `20` | `200` | `16,224` | — | — | — | — | — |
| `6_all_27_op_types_32tx_6op_192` | `32` | `192` | `19,444` | — | — | — | — | — |
| `7_3way_match_max_32tx_192ops` | `32` | `192` | `19,444` | `3` | `424` | `0` | `121,898` | `true` |
| `8_8way_match_max_32tx_192ops` | `32` | `192` | `19,444` | `8` | `424` | `0` | `221,796` | `true` |
| `9_8way_mismatch_max_32tx_192ops` | `32` | `192` | `19,444` | `8` | `424` | `386` | `897,938` | `true` |
| `10_8way_mismatch_20tx_200ops` | `20` | `200` | `16,840` | `8` | `360` | `334` | `804,342` | `true` |

- **Why `MaxProjectedOperationsTotal` was lowered from `256` to `200`:** When all `27` `op_type_counts` keys, `32` txs, `256` ops, and full `CompareProjectionsMulti` `Detail` strings were included under 8-way worst-case mismatch (`450` diffs), the report measured `1,074,646` B (`26,070` B over `1,048,576` B = `1 MiB`). Lowering `MaxProjectedOperationsTotal` to `200` brings worst-case 8-way mismatch reports down to `897,938` B (`> 150 KiB` headroom below `1 MiB`).
- **Final Calibrated Unit 2 Ceilings (enforced without silent truncation):**
  - `MaxProjectedOperationTxs = 32` (`tx_processing` `maxItems: 32`)
  - `MaxProjectedOperationsTotal = 200` (total `op_result_codes` across `tx_processing`)
  - `MaxOperationProjectionBytes = 24576` (`24 KiB`, enforced in both `ParseOperationSemanticProjection`, `ValidateOperationSemanticProjection`, and `CanonicalOperationProjectionJSON`)
