package adapter

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/domain"
)

const (
	// AdapterIDGoIngest is the canonical identifier for the built-in Go ingestion adapter.
	AdapterIDGoIngest = "go-ingest"

	// PinnedGoSDKVersion is the pinned official Stellar Go SDK version for this build slice.
	PinnedGoSDKVersion = "v0.9.0"

	// DefaultGoAdapterVersion is the default version string when built without -ldflags.
	DefaultGoAdapterVersion = "dev"

	// AdapterIDJSXDR is the canonical identifier for the built-in JavaScript XDR adapter.
	AdapterIDJSXDR = "js-xdr"

	// PinnedJSSDKVersion is the pinned official @stellar/stellar-sdk version.
	PinnedJSSDKVersion = "17.4.0"

	// DefaultJSAdapterVersion is the default version of the built-in js-xdr adapter.
	DefaultJSAdapterVersion = "0.1.0"

	// AdapterIDRustXDR is the canonical identifier for the built-in Rust XDR adapter.
	AdapterIDRustXDR = "rust-xdr"

	// PinnedRustSDKVersion is the pinned official stellar-xdr crate version.
	PinnedRustSDKVersion = "30.0.0"

	// DefaultRustAdapterVersion is the default version of the built-in rust-xdr adapter.
	DefaultRustAdapterVersion = "0.1.0"
)

// AdapterSpec defines a trusted, allowlisted adapter entry in the registry.
// Executable paths, fixed arguments, script roots, and versions come exclusively
// from trusted configuration, never from a request or corpus manifest.
type AdapterSpec struct {
	ID                  string
	Version             string
	SDKVersion          string
	BinaryPath          string
	Args                []string
	ScriptRoot          string
	Operations          []string
	SupportedAssertions []domain.AssertionKind
}

// SupportsOperation reports whether the adapter supports the given protocol operation.
func (s AdapterSpec) SupportsOperation(op string) bool {
	for _, supported := range s.Operations {
		if supported == op {
			return true
		}
	}
	return false
}

// Registry holds the allowlisted set of approved adapter executables.
// Production registries contain only project-owned, explicitly configured adapters.
type Registry struct {
	adapters map[string]AdapterSpec
}

// ProductionRegistryConfig configures the built-in production adapter registry.
type ProductionRegistryConfig struct {
	// GoIngestBinaryPath is the trusted path to the compiled go-ingest-adapter binary.
	// Must be non-empty and point to an existing regular executable file.
	GoIngestBinaryPath string

	// GoIngestVersion is the expected adapter version (defaults to DefaultGoAdapterVersion if empty).
	GoIngestVersion string

	// GoSDKVersion is the pinned SDK version (defaults to PinnedGoSDKVersion if empty).
	GoSDKVersion string

	// NodeBinaryPath is the trusted path to the Node.js runtime executable for js-xdr.
	// Optional for Go-only configurations; required when JSXDRScriptPath is set.
	NodeBinaryPath string

	// JSXDRScriptPath is the trusted path to adapters/js-xdr-adapter/src/index.js.
	// When set alongside NodeBinaryPath, js-xdr is registered in the allowlist.
	JSXDRScriptPath string

	// JSXDRScriptRoot is the trusted root directory of the js-xdr-adapter package.
	// Defaults to the parent directory of JSXDRScriptPath's src/ directory if empty.
	JSXDRScriptRoot string

	// JSXDRVersion defaults to DefaultJSAdapterVersion if empty.
	JSXDRVersion string

	// JSSDKVersion defaults to PinnedJSSDKVersion if empty.
	JSSDKVersion string

	// RustXDRBinaryPath is the trusted path to the compiled rust-xdr-adapter executable.
	// Optional; when set, rust-xdr is registered in the allowlist.
	RustXDRBinaryPath string

	// RustXDRVersion defaults to DefaultRustAdapterVersion if empty.
	RustXDRVersion string

	// RustSDKVersion defaults to PinnedRustSDKVersion if empty.
	RustSDKVersion string
}

// NewProductionRegistry constructs the production adapter registry containing
// only the built-in project-owned adapters (go-ingest, and optionally js-xdr when configured).
//
// No test adapters, plugins, or arbitrary user-supplied executables are ever registered here.
func NewProductionRegistry(cfg ProductionRegistryConfig) (*Registry, error) {
	if strings.TrimSpace(cfg.GoIngestBinaryPath) == "" {
		return nil, fmt.Errorf("%w: go-ingest binary path must not be empty", ErrAdapterUnavailable)
	}

	cleanGoPath, err := cleanAbsPath(cfg.GoIngestBinaryPath)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to resolve go-ingest binary path %q: %v", ErrAdapterUnavailable, cfg.GoIngestBinaryPath, err)
	}

	adapterVersion := strings.TrimSpace(cfg.GoIngestVersion)
	if adapterVersion == "" {
		adapterVersion = DefaultGoAdapterVersion
	}

	sdkVersion := strings.TrimSpace(cfg.GoSDKVersion)
	if sdkVersion == "" {
		sdkVersion = PinnedGoSDKVersion
	}

	adapters := map[string]AdapterSpec{
		AdapterIDGoIngest: {
			ID:                  AdapterIDGoIngest,
			Version:             adapterVersion,
			SDKVersion:          sdkVersion,
			BinaryPath:          cleanGoPath,
			Operations:          []string{OperationDecodeLedgerMeta, OperationDecodeLedgerOperations},
			SupportedAssertions: domain.AllAssertionKinds(),
		},
	}

	hasNode := strings.TrimSpace(cfg.NodeBinaryPath) != ""
	hasScript := strings.TrimSpace(cfg.JSXDRScriptPath) != ""
	if hasNode != hasScript {
		return nil, fmt.Errorf("%w: both NodeBinaryPath and JSXDRScriptPath must be provided to register js-xdr", ErrAdapterUnavailable)
	}

	if hasNode && hasScript {
		cleanNodePath, err := cleanAbsPath(cfg.NodeBinaryPath)
		if err != nil {
			return nil, fmt.Errorf("%w: failed to resolve node binary path %q: %v", ErrAdapterUnavailable, cfg.NodeBinaryPath, err)
		}
		cleanScriptPath, err := cleanAbsPath(cfg.JSXDRScriptPath)
		if err != nil {
			return nil, fmt.Errorf("%w: failed to resolve js-xdr script path %q: %v", ErrAdapterUnavailable, cfg.JSXDRScriptPath, err)
		}

		scriptRoot := strings.TrimSpace(cfg.JSXDRScriptRoot)
		if scriptRoot == "" {
			scriptRoot = filepath.Dir(filepath.Dir(cleanScriptPath))
		}
		cleanScriptRoot, err := cleanAbsPath(scriptRoot)
		if err != nil {
			return nil, fmt.Errorf("%w: failed to resolve js-xdr script root %q: %v", ErrAdapterUnavailable, scriptRoot, err)
		}

		jsVer := strings.TrimSpace(cfg.JSXDRVersion)
		if jsVer == "" {
			jsVer = DefaultJSAdapterVersion
		}
		jsSDKVer := strings.TrimSpace(cfg.JSSDKVersion)
		if jsSDKVer == "" {
			jsSDKVer = PinnedJSSDKVersion
		}

		adapters[AdapterIDJSXDR] = AdapterSpec{
			ID:                  AdapterIDJSXDR,
			Version:             jsVer,
			SDKVersion:          jsSDKVer,
			BinaryPath:          cleanNodePath,
			Args:                []string{cleanScriptPath},
			ScriptRoot:          cleanScriptRoot,
			Operations:          []string{OperationDecodeLedgerMeta, OperationDecodeLedgerOperations},
			SupportedAssertions: domain.AllAssertionKinds(),
		}
	}

	if strings.TrimSpace(cfg.RustXDRBinaryPath) != "" {
		cleanRustPath, err := cleanAbsPath(cfg.RustXDRBinaryPath)
		if err != nil {
			return nil, fmt.Errorf("%w: failed to resolve rust-xdr binary path %q: %v", ErrAdapterUnavailable, cfg.RustXDRBinaryPath, err)
		}

		rustVer := strings.TrimSpace(cfg.RustXDRVersion)
		if rustVer == "" {
			rustVer = DefaultRustAdapterVersion
		}
		rustSDKVer := strings.TrimSpace(cfg.RustSDKVersion)
		if rustSDKVer == "" {
			rustSDKVer = PinnedRustSDKVersion
		}

		adapters[AdapterIDRustXDR] = AdapterSpec{
			ID:                  AdapterIDRustXDR,
			Version:             rustVer,
			SDKVersion:          rustSDKVer,
			BinaryPath:          cleanRustPath,
			Operations:          []string{OperationDecodeLedgerMeta, OperationDecodeLedgerOperations},
			SupportedAssertions: domain.AllAssertionKinds(),
		}
	}

	return &Registry{adapters: adapters}, nil
}

func cleanAbsPath(p string) (string, error) {
	clean := filepath.Clean(strings.TrimSpace(p))
	if !filepath.IsAbs(clean) {
		return filepath.Abs(clean)
	}
	return clean, nil
}

// ListIDs returns the sorted list of registered adapter IDs.
func (r *Registry) ListIDs() []string {
	if r == nil {
		return nil
	}
	ids := make([]string, 0, len(r.adapters))
	for id := range r.adapters {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// Lookup returns a defensive copy of the AdapterSpec for adapterID.
func (r *Registry) Lookup(adapterID string) (AdapterSpec, error) {
	if r == nil {
		return AdapterSpec{}, fmt.Errorf("%w: registry is nil", ErrAdapterUnavailable)
	}
	spec, ok := r.adapters[adapterID]
	if !ok {
		return AdapterSpec{}, fmt.Errorf("%w: adapter %q is not in the allowlisted registry", ErrAdapterUnavailable, adapterID)
	}
	if len(spec.Args) > 0 {
		argsCopy := make([]string, len(spec.Args))
		copy(argsCopy, spec.Args)
		spec.Args = argsCopy
	}
	if len(spec.Operations) > 0 {
		opsCopy := make([]string, len(spec.Operations))
		copy(opsCopy, spec.Operations)
		spec.Operations = opsCopy
	}
	if len(spec.SupportedAssertions) > 0 {
		assertCopy := make([]domain.AssertionKind, len(spec.SupportedAssertions))
		copy(assertCopy, spec.SupportedAssertions)
		spec.SupportedAssertions = assertCopy
	}
	return spec, nil
}

// Resolve looks up an adapter by target identity, verifies version and SDK
// compatibility, checks operation support, and verifies that the resolved
// binary (and any fixed script argument) exists and is valid.
func (r *Registry) Resolve(target RequestTarget, operation string) (AdapterSpec, error) {
	spec, err := r.Lookup(target.AdapterID)
	if err != nil {
		return AdapterSpec{}, err
	}

	if target.AdapterVersion != spec.Version {
		return AdapterSpec{}, fmt.Errorf("%w: requested adapter_version %q does not match registered %q",
			ErrAdapterIdentityMismatch, target.AdapterVersion, spec.Version)
	}

	if target.SDKVersion != spec.SDKVersion {
		return AdapterSpec{}, fmt.Errorf("%w: requested sdk_version %q does not match registered %q",
			ErrAdapterIdentityMismatch, target.SDKVersion, spec.SDKVersion)
	}

	if !spec.SupportsOperation(operation) {
		return AdapterSpec{}, fmt.Errorf("%w: adapter %q does not support operation %q",
			ErrInvalidRequest, spec.ID, operation)
	}

	if err := verifyExecutableFile(spec.BinaryPath); err != nil {
		return AdapterSpec{}, err
	}

	if spec.ScriptRoot != "" {
		if len(spec.Args) != 1 {
			return AdapterSpec{}, fmt.Errorf("%w: script adapter %q requires exactly 1 fixed script argument", ErrAdapterUnavailable, spec.ID)
		}
		if err := verifyScriptFile(spec.Args[0], spec.ScriptRoot); err != nil {
			return AdapterSpec{}, err
		}
	}

	return spec, nil
}

// verifyExecutableFile ensures the binary path exists, is a regular file (after
// resolving symlinks), and has executable permissions on POSIX platforms.
func verifyExecutableFile(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("%w: adapter binary %q does not exist", ErrAdapterUnavailable, path)
		}
		return fmt.Errorf("%w: failed to stat adapter binary %q: %v", ErrAdapterUnavailable, path, err)
	}

	if !info.Mode().IsRegular() {
		return fmt.Errorf("%w: adapter binary %q is not a regular file (mode %s)", ErrAdapterUnavailable, path, info.Mode().Type())
	}

	if runtime.GOOS != "windows" {
		if info.Mode().Perm()&0o111 == 0 {
			return fmt.Errorf("%w: adapter binary %q is not executable (mode %s)", ErrAdapterUnavailable, path, info.Mode().Perm())
		}
	}

	return nil
}

// verifyScriptFile ensures scriptPath is an existing regular file strictly inside
// scriptRoot after resolving symlinks, preventing path injection or symlink escape.
func verifyScriptFile(scriptPath, scriptRoot string) error {
	resolvedRoot, err := filepath.EvalSymlinks(scriptRoot)
	if err != nil {
		return fmt.Errorf("%w: failed to resolve script root %q: %v", ErrAdapterUnavailable, scriptRoot, err)
	}
	rootInfo, err := os.Stat(resolvedRoot)
	if err != nil || !rootInfo.IsDir() {
		return fmt.Errorf("%w: script root %q is not a valid directory", ErrAdapterUnavailable, scriptRoot)
	}

	resolvedScript, err := filepath.EvalSymlinks(scriptPath)
	if err != nil {
		return fmt.Errorf("%w: failed to resolve adapter script %q: %v", ErrAdapterUnavailable, scriptPath, err)
	}

	rel, err := filepath.Rel(resolvedRoot, resolvedScript)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return fmt.Errorf("%w: adapter script %q escapes approved root %q", ErrAdapterUnavailable, scriptPath, scriptRoot)
	}

	info, err := os.Stat(resolvedScript)
	if err != nil {
		return fmt.Errorf("%w: failed to stat adapter script %q: %v", ErrAdapterUnavailable, scriptPath, err)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%w: adapter script %q is not a regular file", ErrAdapterUnavailable, scriptPath)
	}
	return nil
}
