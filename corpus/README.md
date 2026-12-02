# Corpus Contribution and Review Guide

This directory holds corpus case definitions and documentation for Stellar Integrity Workbench. All corpus cases are governed by [`docs/evidence-policy.md`](../docs/evidence-policy.md) and validated against [`schemas/corpus-manifest.schema.json`](../schemas/corpus-manifest.schema.json) (`1.0.0`).

## 1. Proposing a New Corpus Case

1. **Choose the accurate classification:**
   - `verified_ledger_sample`: Authentic Stellar ledger-close metadata from a traceable public archive (`galexie_archive`, `captive_core`, or `rpc_endpoint`) with `source.url`, `source.retrieved_at`, positive `network.ledger_sequence`, and `network.protocol_version`.
   - `historical_regression`: Documented upstream SDK/indexer defect citing `upstream_issue`, `upstream_pr`, `advisory`, or `other` (with URL or repository + issue/PR number).
   - `reproduced_regression`: A `historical_regression` that has been independently executed and reproduced, including a complete `reproduction` object (`affected_implementation`, `fixed_implementation`, and `differential_evidence` with `evidence_ref` and `sha256`).
   - `synthetic_fixture`: Constructed or mutated fixture with `source.kind: "synthetic_construction"` and `network.name` containing `synthetic` or `standalone` (never `Mainnet`, `Testnet`, or `Futurenet`).
   - `unverified`: Candidate case whose provenance or expected behavior is still under review.
2. **Place the input object** at a canonical corpus-relative path (no `..`, no backslashes, no absolute paths) under your local corpus root. Large real ledger captures must **not** be committed to Git; document reproducible retrieval instructions instead (see [`docs/validation/ledger-sample-65695102.md`](../docs/validation/ledger-sample-65695102.md)).
3. **Compute exact integrity metadata** (`sha256` and `byte_length`) over the exact unparsed bytes consumed by the worker. If the worker consumes a standalone `LedgerCloseMeta` extracted and re-serialized from a compressed batch, record that extraction step and hash the standalone file honestly.
4. **Author the manifest** using only the 5 supported v1 assertion kinds (`ledger_sequence_equals`, `transaction_count_equals`, `transaction_hash_present`, `decoded_type_equals`, `input_hash_equals`) and without any local machine paths or credentials.

## 2. Validating a Manifest

Validate manifests locally with `corpus.ValidateManifestBytes` (or by running `workbench-worker run` against a local corpus root):

```bash
go test ./internal/corpus/... -count=1
```

`workbench-worker` also runs `reportsafety.ValidateJSON` on raw manifest bytes before schema parsing and rejects manifests containing recognizable local paths or credentials with exit code `2`.

## 3. Review and Promotion Criteria

- **Verified Ledger Sample:** Reviewer must independently verify the public source URL, retrieval timestamp, extraction steps (if derived from a batch), exact SHA-256, and closed ledger sequence.
- **Reproduced Regression:** Reviewer must verify the `affected_implementation`, `fixed_implementation`, and `differential_evidence` artifact hash. Passing an ordinary test run never auto-promotes an `unverified` case.
