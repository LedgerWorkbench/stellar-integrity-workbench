package reporting

import (
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/evidence"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/reportsafety"
)

// ErrUnsafeReportContent is returned when a report renderer detects
// recognizable sensitive content (such as local filesystem paths, credentials,
// tokens, PEM private keys, Stellar secret keys, sensitive object properties,
// or sensitive URL parameters) in the manifest. Renderers fail closed without
// emitting or mutating content.
var ErrUnsafeReportContent = reportsafety.ErrUnsafeReportContent

// validateReportSafety delegates sensitive-content inspection to the shared
// reportsafety package, failing closed with ErrUnsafeReportContent without
// echoing secret values or mutating the manifest.
func validateReportSafety(manifest *evidence.Manifest) error {
	return reportsafety.ValidateValue(manifest)
}
