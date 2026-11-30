# Replay Lifecycle, Outcome Model, and Exit Codes

This document describes the implemented execution lifecycle in `internal/domain/run.go`, `internal/domain/result.go`, and `cmd/workbench-worker/worker.go`.

## 1. Execution States (`domain.RunState`)

The worker tracks each replay run through the following states:

```text
queued -> fetching -> verifying_input -> decoding -> processing -> asserting -> reporting -> completed

Any active stage may transition to terminal alternative states:
  -> failed
  -> cancelled
```

- **Non-terminal states:** `queued`, `fetching`, `verifying_input`, `decoding`, `processing`, `asserting`, `reporting`
- **Terminal states (`IsTerminal() == true`):** `completed`, `failed`, `cancelled`

In `cmd/workbench-worker/worker.go`:
1. `queued`: Initialized after `run_<hex>` ID generation.
2. `fetching`: Bounded manifest read (`MaxManifestBytes`), raw `reportsafety.ValidateJSON` check, and `corpus.ValidateManifestBytes`.
3. `verifying_input`: `localfile.Store.LoadAndVerifyInput` (`os.Root` confinement, regular-file check, byte length and SHA-256 verification).
4. `decoding`: `adapter.Init()`, registry resolution (`go-ingest` only), and `ProcessRunner` initialization.
5. `processing`: `ProcessRunner.Run` execution and strict `SemanticProjection` decoding/mapping (`assertion.ProjectionFromGoIngest`).
6. `asserting`: `assertion.Evaluate` over all manifest expectations.
7. `reporting`: `completed_at` recorded, `run.State = completed`, `run.Outcome` assigned, `evidence.WriteBundle` + `VerifyBundle`, and `reporting.RenderJSON` / `RenderMarkdown` written exclusively (`O_EXCL`, `0400`).

## 2. Conformance Outcome Model (`domain.RunOutcome`)

Execution state is strictly decoupled from semantic conformance outcome:

| `domain.RunState` | `domain.RunOutcome` | Meaning |
|---|---|---|
| `completed` | `pass` | All required assertions passed. |
| `completed` | `regression` | One or more required assertions failed. |
| `completed` | `inconclusive` | No assertion failed, and at least one was `inconclusive` (or mixed `pass` + `skipped`). |
| `completed` | `not_applicable` | All assertions were `skipped` (adapter lacked required capability). |
| `failed` | `null` | Operational, adapter, projection, or internal error prevented completion. |
| `cancelled` | `null` | Context cancellation (`SIGINT`/`SIGTERM` or caller cancel) stopped the run. |

`domain.DeriveOutcome` rejects empty assertion lists or unrecognized statuses with an error.

## 3. Failure Handling and Cancellation Behavior

- **Pre-adapter input/manifest errors** (invalid JSON, `reportsafety.ErrUnsafeReportContent`, schema validation failure, `object_path` mismatch, missing/corrupt input): fail immediately with exit code `2` without invoking the adapter or creating an evidence bundle.
- **Adapter execution errors** (`ProcessRunner.Run` returns `ErrAdapterTimeout`, `ErrAdapterProcessFailure`, `ErrAdapterOutputTooLarge`, `ErrAdapterMalformedOutput`, etc.): transition to `failed` (`Outcome: nil`), record UTC `completed_at`, and persist failed-run evidence (`manifest.json`).
- **Context cancellation** (`ErrAdapterCancelled` or `context.Canceled`): if before run start, exit `7`; if during `ProcessRunner.Run`, transition to `cancelled` (`Outcome: nil`), record UTC `completed_at`, persist cancelled-run evidence, and exit `7`.
- **Non-zero adapter exit or non-`completed` status** (e.g., invalid XDR `decode.status = "invalid_input"`): transition to `failed` (`Outcome: nil`), preserve `AdapterOutput` (`adapter-stdout.json`), persist evidence, and exit `3`.
- **Downstream projection or assertion errors** (`SemanticProjection` decode/trailing-data/`ProjectionFromGoIngest` failure -> exit `3`; `assertion.Evaluate` error -> exit `5`): transition to `failed` (`Outcome: nil`), preserve `AdapterOutput`, and persist failed-run evidence via `failAndPersistEvidence`.
- **Persistence errors:** Never silently discarded. If persisting failed-run evidence fails due to `reportsafety.ErrUnsafeReportContent`, the worker exits `2` (`unsafe_report_content`) without creating a bundle; otherwise it returns a combined error preserving both the original processing error and the persistence error (`errors.Join`).

## 4. Documented CLI Exit Codes

| Exit Code | Constant | Meaning |
|---:|---|---|
| `0` | `exitOK` | Completed run with `pass` (or `help`/`version`) |
| `1` | `exitUsageError` | Invalid command, missing required flags, or usage error |
| `2` | `exitInputError` | Invalid manifest, unsafe/missing input, size/hash mismatch, or unsafe manifest/report content |
| `3` | `exitAdapterError` | Adapter unavailable, timeout, process failure, unsupported format/operation, or invalid adapter response/projection |
| `4` | `exitAssertionFailure` | Completed run with `regression` |
| `5` | `exitInternalError` | Internal error, assertion evaluation error, evidence write/verification failure, or report-generation failure |
| `6` | `exitInconclusive` | Completed run with `inconclusive` outcome |
| `7` | `exitCancelled` | Cancelled run |
| `8` | `exitNotApplicable` | Completed run with `not_applicable` outcome |
