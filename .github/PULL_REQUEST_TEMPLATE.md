## Summary

<!-- Briefly describe what this pull request changes and why. -->

## Scope

- [ ] Core Go engine / worker (`cmd/`, `internal/`)
- [ ] JavaScript adapter (`adapters/js-xdr-adapter/`)
- [ ] Rust adapter (`adapters/rust-xdr-adapter/`)
- [ ] Schemas or corpus fixtures (`schemas/`, `corpus/`)
- [ ] Documentation, CI, or governance (`docs/`, `.github/`, `README.md`, `PROJECT-STATUS.md`)

## Verification Checklist

See [`CONTRIBUTING.md`](../CONTRIBUTING.md) for full toolchain and validation requirements.

- [ ] `(cd adapters/js-xdr-adapter && npm ci && npm run check && npm test)` (if applicable)
- [ ] `(cd adapters/rust-xdr-adapter && cargo fmt --check && cargo check --locked && cargo test --locked && cargo build --release --locked)` (if applicable)
- [ ] `gofmt -l .` produces no output (if Go files changed)
- [ ] `go test ./... -count=1` and `go test -race ./... -count=1` pass (if Go files changed)
- [ ] `go vet ./...`, `go build ./...`, and `go mod verify` pass (if Go files changed)
- [ ] `git diff --check` is clean

## Integrity & Security Boundaries

- [ ] No secrets, tokens, private keys, or local machine paths added
- [ ] No unapproved large raw XDR binaries committed
- [ ] Existing security boundaries (`os.Root` confinement, `O_EXCL` immutable writes, `reportsafety`, adapter allowlists) preserved
- [ ] Documentation reflects only verified, implemented behavior
