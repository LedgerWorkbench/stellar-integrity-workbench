# `OperationSemanticProjection` (`ops-1`) Contract & Empirical Resource Budget

This document specifies the `ops-1` operation-level semantic projection (`internal/adapter/op_projection.go`, `internal/adapter/op_enums.go`, `schemas/operation-semantic-projection.schema.json`) and records the mandatory Phase 9 Unit 2 empirical size measurements.

## 1. Contract Summary (`ops-1`)

- **Opt-in Protocol v1 Request:** `schemas/adapter-request.schema.json` (`schema_version: "1"`) extends `operation` to `["decode_ledger_meta", "decode_ledger_operations"]`, keeping `decode_ledger_meta` as the default and preserving `LedgerSemanticProjection` v1 unchanged.
- **Top-Level Fields (`additionalProperties: false`):**
  - `projection_version`: `"ops-1"` (`const`)
  - `xdr_type`: `"LedgerCloseMeta"` (`const`)
  - `outer_variant`: `0`, `1`, or `2` (`int32`)
  - `ledger`: `{ sequence, protocol_version, close_time_unix, ledger_hash, previous_ledger_hash }`
  - `tx_set_summary`: `{ envelope_count, envelope_type_counts: { tx_v0, tx, fee_bump }, op_type_counts: map<OperationType, uint32>, muxed_source_count }`
  - `tx_processing`: ordered array (in `tx_processing` application order, `<= 32` entries) of `{ tx_hash, tx_result_code, has_inner_result, inner_tx_result_code, tx_meta_version, op_meta_count, op_result_codes[] }`.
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

Measured in `internal/evidence/op_budget_test.go` (`TestOperationBudgetMeasurements`) using `json.Marshal` for `ops-1` and `json.MarshalIndent` for `ComparisonReportV2`:

| Scenario | Txs | Ops | Projection (B) | Adapters | Compared Leaves | Discrepancies | `ComparisonReportV2` (B) | `<= 1 MiB` (`1,048,576` B)? |
|---|---|---|---|---|---|---|---|---|
| `1_small_1tx_1op` | `1` | `1` | `766` | — | — | — | — | — |
| `2_typical_10tx_2op` | `10` | `20` | `3,253` | — | — | — | — | — |
| `8_3way_match_256tx_10op` | `256` | `2560` | `125,967` | `3` | `4,097` | `0` | `1,020,328` | `true` |
| `9_8way_match_256tx_10op` | `256` | `2560` | `125,967` | `8` | `4,097` | `0` | `1,727,580` | **`false`** |
| `10_8way_mismatch_256tx_10op` | `256` | `2560` | `128,527` | `8` | `4,097` | `4,097` | `7,681,336` | **`false`** |
| `11_8way_mismatch_128tx_4op` | `128` | `512` | `42,894` | `8` | `1,281` | `1,281` | `2,312,308` | **`false`** |
| `12_8way_mismatch_64tx_4op` | `64` | `256` | `21,708` | `8` | `641` | `641` | `1,158,508` | **`false`** |
| `13_8way_mismatch_32tx_4op` | `32` | `128` | `11,116` | `8` | `321` | `321` | `582,028` | `true` |
| `14_8way_mismatch_32tx_8op_256` | `32` | `256` | `14,700` | `8` | `449` | `449` | `836,116` | **`true`** |

- **Cause of `128 KiB` / `256`-tx overflow:** `ComparisonReportV2` repeats every compared leaf value across all `N` adapters inside `field_comparisons` and again inside `discrepancies` (`groups` + `detail`) using `json.MarshalIndent`.
- **Calibrated Unit 2 Ceilings (enforced without silent truncation):**
  - `MaxProjectedOperationTxs = 32` (`tx_processing` `maxItems: 32`)
  - `MaxProjectedOperationsTotal = 256` (total `op_result_codes` across `tx_processing`)
  - `MaxOperationProjectionBytes = 24576` (`24 KiB`)
  With these bounds, worst-case 8-way mismatch reports (`449`–`458` leaves) measure `836,116` B, leaving `> 200 KiB` headroom below `evidence.MaxManifestBytes` (`1,048,576` B = `1 MiB`).
