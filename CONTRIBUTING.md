# Contributing to Stellar Integrity Workbench

Thank you for contributing to Stellar Integrity Workbench. All contributions must preserve strict provenance integrity, truthful reporting, and deterministic verification.

## Development Setup

- **Go toolchain:** Go 1.25 or newer (`go 1.25.0` in `go.mod`).
- **Node.js toolchain:** Node.js 24 (`24.21.0`) for `adapters/js-xdr-adapter`.
- **Rust toolchain:** Stable Rust (`1.97.1` / `cargo 1.97.1`, `stellar-xdr` crate MSRV `1.87.0`) for `adapters/rust-xdr-adapter`.
- **Pinned Stellar SDKs:** `github.com/stellar/go-stellar-sdk v0.9.0`, `@stellar/stellar-sdk@17.4.0`, and `stellar-xdr = "=30.0.0"` (do not upgrade without an explicit architecture/compatibility decision).
- **C compiler:** Required for `go test -race`.

## Required Local Validation

Run all of the following commands before opening a pull request or pushing changes:

```bash
(cd adapters/js-xdr-adapter && npm ci && npm run check && npm test)
(cd adapters/rust-xdr-adapter && cargo fmt --check && cargo check --locked && cargo test --locked && cargo build --release --locked)
gofmt -l .
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
go build ./...
go mod verify
git diff --check
```

- All Go files must be formatted with `gofmt` (`gofmt -l .` must produce no output).
- Tests must not require live Mainnet/Testnet network access or uncommitted local sample binaries.
- Never weaken, skip, or delete assertions to make tests pass.

## Corpus Contribution Rules

1. **Immutability and provenance:** Never fabricate hashes, ledger sequences, protocol versions, or source URLs. Unknown optional fields must be `null`.
2. **Accurate classification:** Follow [`docs/evidence-policy.md`](docs/evidence-policy.md) and [`corpus/README.md`](corpus/README.md) strictly:
   - Synthetic fixtures must use `classification: "synthetic_fixture"`, `source.kind: "synthetic_construction"`, and a network name containing `synthetic` or `standalone` (never `Mainnet`, `Testnet`, or `Futurenet`).
   - Verified ledger samples must document authentic public provenance, exact SHA-256, and retrieval timestamp.
   - Reproduced regressions require structured differential evidence (`affected_implementation`, `fixed_implementation`, and `differential_evidence`).
3. **No secrets or local paths:** Manifests must not contain local machine paths (`/home/...`, `C:\...`), credentials, tokens, or private keys.
4. **No large binaries:** Do not commit raw multi-megabyte XDR ledger captures to Git unless explicitly approved.

## Code and Documentation Standards

- Keep execution state (`completed`, `failed`, `cancelled`) strictly separated from conformance outcome (`pass`, `regression`, `inconclusive`, `not_applicable`).
- Preserve `os.Root` path confinement, `O_EXCL` immutable writes, and pre-persistence `internal/reportsafety` checks.
- Document only implemented behavior; mark deferred work explicitly.
