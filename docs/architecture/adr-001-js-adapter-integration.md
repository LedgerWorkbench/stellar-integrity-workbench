# ADR-001: JavaScript Adapter Integration and Cross-SDK Conformance Architecture

**Status:** Accepted (Phase 7, Unit 0)
**Date:** 2026-12-02
**Branch:** `feat/js-adapter-conformance` (branched from Phase 6 baseline `620d8f3c0a627f693060d97a523cc27575ef5c6a`)

## 1. Context

Phase 6 delivered `workbench-worker` and the allowlisted `go-ingest` adapter (`github.com/stellar/go-stellar-sdk v0.9.0`, Go `1.25.x`). Phase 7 adds a second independent Stellar XDR implementation (`js-xdr` using `@stellar/stellar-sdk@17.4.0` on Node.js `v24.21.0` LTS) and a cross-SDK comparison capability.

Phase 6 source inspection identified four coupling points that must be addressed cleanly:
1. `internal/adapter.AdapterSpec` only stores a single `BinaryPath` with no fixed `Args`, and `ProcessRunner` invokes `exec.CommandContext(runCtx, spec.BinaryPath)` with zero arguments.
2. `internal/adapter.NewProductionRegistry` registers only `go-ingest`.
3. `internal/adapter/goingest.SemanticProjection` is imported directly by `internal/assertion`, `internal/evidence`, and `cmd/workbench-worker`.
4. `internal/evidence.WriteBundle` hardcodes `input.AdapterTarget.AdapterID == adapter.AdapterIDGoIngest` and `assertion.GoIngestSupportedKinds()`.

## 2. Decisions

### 2.1 Shared Semantic Projection Contract (`internal/adapter`)
- Move the implementation-neutral `LedgerSemanticProjection` contract (version `"1"`, `MaxProjectedTxHashes = 256`), strict single-document JSON decoder/validator, and canonical SHA-256 projection hash function into `internal/adapter`.
- Retain `goingest.SemanticProjection` as a type alias to `adapter.LedgerSemanticProjection` so observable Go adapter JSON and existing callers remain unchanged.
- `internal/assertion`, `internal/evidence`, and `cmd/workbench-worker` depend on `internal/adapter` rather than `internal/adapter/goingest`, eliminating Go-adapter-specific coupling without introducing import cycles.

### 2.2 Trusted Multi-Runtime Process Launch (`internal/adapter`)
- Extend `AdapterSpec` with:
  - `BinaryPath string`: trusted absolute path to the executable (`go-ingest-adapter` or `node`).
  - `Args []string`: fixed, trusted arguments supplied exclusively by `NewProductionRegistry` (empty for `go-ingest`; `[]string{<resolved entry script>}` for `js-xdr`).
  - `ScriptRoot string`: for script-based adapters, the trusted package root directory (`adapters/js-xdr-adapter`) used to verify that the resolved entry script is a regular file inside the approved installation layout (after symlink resolution).
  - `SupportedAssertions []domain.AssertionKind`: trusted capability list owned by the registry, not adapter self-reporting.
- `ProcessRunner.Run` continues to invoke `exec.CommandContext(runCtx, spec.BinaryPath, spec.Args...)` directly — never via `sh -c`, `bash -c`, or any shell.
- Neither corpus manifests, protocol requests, nor free-form CLI flags can override `BinaryPath`, `Args`, `ScriptRoot`, `AdapterVersion`, or `SDKVersion`.
- `minimalEnvironment()` continues to strip host credentials, tokens, and `NODE_OPTIONS`.

### 2.3 Verified `@stellar/stellar-sdk@17.4.0` XDR APIs
- Decode raw `Uint8Array` bytes via `xdr.LedgerCloseMeta.fromXdr(inputBytes)`.
- Switch explicitly on the decoded union discriminant (`"v0"`, `"v1"`, `"v2"`).
- Convert `BytesValue` hashes to lowercase hex and range-check `bigint` `closeTime` before converting to JSON number.
- Derive `txProcessing` transaction hashes in processing order (capped at `256` with `hashes_truncated`), count `txSuccess` and `txFeeBumpInnerSuccess` as successful (matching Go `ingest/ledger.TransactionCounts`), and validate envelope counts against `txProcessing.length` across `TransactionSet` (V0) and `GeneralizedTransactionSet` / `TransactionSetV1.phases()` (V1/V2).

### 2.4 Backward-Compatible Worker Selection & Comparison
- `workbench-worker run` defaults to `--adapter go-ingest` so all Phase 6 invocations remain backward-compatible, with `--adapter js-xdr` selecting the registered JavaScript adapter.
- `workbench-worker compare` verifies the manifest and input once, runs both `go-ingest` and `js-xdr` with distinct run IDs and isolated per-run temp workspaces, preserves both immutable run bundles, compares every `projection_version: "1"` field and canonical projection hash, and writes an immutable, schema-validated, `reportsafety`-checked comparison report (`schemas/comparison-report.schema.json`).

## 3. Consequences
- Positive: Zero shell invocation, zero user-controlled executable/script paths, preserved Phase 6 Go behavior, and deterministic cross-SDK comparison.
- Limitations: `ProcessRunner` remains a bounded subprocess runner, not a full OS container/cgroup/network-namespace sandbox; `js-xdr` requires Node.js `v24.x` (`v24.21.0` tested) and `npm ci` in `adapters/js-xdr-adapter`.
