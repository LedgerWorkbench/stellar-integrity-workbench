# Security Policy

## Audit Status

**Stellar Integrity Workbench has not undergone an independent security audit.** Do not treat this repository as audited or production-hardened for untrusted multi-tenant execution.

## Threat Model

The core engine processes untrusted corpus manifests and untrusted `LedgerCloseMeta` XDR binary inputs on a developer or CI machine. Key threats addressed by the current local implementation include:

1. **Path traversal and special-file DoS:** Untrusted `object_path` values or symlinks attempting to read files outside the corpus root, or FIFOs/devices blocking worker reads.
2. **Input/output resource exhaustion:** Oversized manifests, oversized XDR inputs, or runaway adapter stdout/stderr exhausting memory or disk.
3. **Command injection and credential leakage:** Untrusted manifests or requests attempting to execute arbitrary binaries/shells or inherit host environment tokens (`GITHUB_TOKEN`, cloud credentials).
4. **Sensitive data persistence or log leakage:** Local filesystem paths, tokens, keys, or credential-like properties in manifests, adapter outputs, or validation errors leaking into persisted evidence bundles, reports, stdout, or CLI stderr logs.
5. **Evidence tampering or silent coercion:** Post-run mutation of captured adapter output, fabricated assertion outcomes, or conflating operational failures with semantic conformance regressions.

## Implemented Protections

- **Root-confined file access:** `internal/source/localfile` and `internal/evidence` confine filesystem operations with Go 1.25 `os.Root`, reject symlinks and non-regular files (with `O_NONBLOCK` on POSIX to prevent FIFO hangs), and verify exact byte lengths and SHA-256 digests before processing.
- **Allowlisted process runner:** `internal/adapter.ProcessRunner` resolves only the built-in `go-ingest`, `js-xdr`, and `rust-xdr` adapters via `NewProductionRegistry`, executes `exec.CommandContext` directly without a shell or arbitrary arguments (for `js-xdr`, a trusted `node` binary and fixed repository script path only; for `go-ingest` and `rust-xdr`, trusted compiled executables only), uses a stripped environment (`LC_ALL=C`, `LANG=C`, plus `SYSTEMROOT` on Windows, stripping `NODE_OPTIONS` and `LD_PRELOAD`), stages read-only (`0400`) input in a unique `0700` per-run directory, enforces hard timeouts and cancellation, and bounds stdout (`max_output_bytes`) and stderr (`MaxStderrBytes`).
- **Pre-parse and pre-persistence sensitive-content validation:** `internal/reportsafety` scans raw corpus manifests before `corpus.ValidateManifestBytes` and scans complete in-memory evidence manifests and pending JSON artifacts (`adapter-stdout.json`, `semantic-projection.json`, `assertions.json`) before `evidence.WriteBundle` creates any run directory. Pattern-based detection is **defense in depth** and does not guarantee identification of all possible secrets.
- **Sanitized CLI error logging:** `cmd/workbench-worker` logs only sanitized error codes, exit codes, and fixed safe messages to stderr/stdout, never raw untrusted error causes.
- **Immutable evidence and independent verification:** `evidence.WriteBundle` writes artifacts and `manifest.json` exclusively (`O_EXCL`, `0400`) and runs `evidence.VerifyBundle` (read-only) to verify hashes, lengths, and absence of unlisted files.

## Known Isolation Limitations

- `ProcessRunner` does not provide OS container isolation, memory cgroups/`RLIMIT_AS` enforcement, Linux network namespaces, or guaranteed grandchild process-tree reaping. Deployments handling untrusted inputs must enforce memory and outbound network restrictions externally at the container/host level.

## Responsible Disclosure

If you discover a security vulnerability in Stellar Integrity Workbench:

1. **Do not** open a public GitHub issue with exploit details or sensitive proof-of-concept data.
2. Report the issue privately to the repository maintainers via GitHub Security Advisories (`https://github.com/LedgerWorkbench/stellar-integrity-workbench/security/advisories/new`) or private maintainer contact.
3. Include a clear description of the affected component, reproduction steps, and potential impact.
