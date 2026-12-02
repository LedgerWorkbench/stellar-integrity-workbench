package evidence

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/adapter"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/corpus"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/domain"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/reportsafety"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/schemas"
)

const (
	// ComparisonSchemaVersion is the current comparison report schema version.
	ComparisonSchemaVersion = "1.0.0"

	// ComparisonStatus constants.
	ComparisonStatusMatch        = "match"
	ComparisonStatusMismatch     = "mismatch"
	ComparisonStatusInconclusive = "inconclusive"
	ComparisonStatusFailed       = "failed"

	// FieldComparisonStatus constants.
	FieldMatch       = "match"
	FieldMismatch    = "mismatch"
	FieldUnavailable = "unavailable"
)

var (
	comparisonSchemaOnce sync.Once
	comparisonSchema     *jsonschema.Schema
	comparisonSchemaErr  error
)

// ComparisonReport is the versioned, schema-validated cross-SDK comparison record.
type ComparisonReport struct {
	SchemaVersion    string                `json:"schema_version"`
	ComparisonID     string                `json:"comparison_id"`
	CaseID           string                `json:"case_id"`
	Classification   domain.Classification `json:"classification"`
	CreatedAt        string                `json:"created_at"`
	Status           string                `json:"status"`
	Input            ComparisonInput       `json:"input"`
	Runs             []ComparisonRunRef    `json:"runs"`
	FieldComparisons []FieldComparison     `json:"field_comparisons"`
	Discrepancies    []Discrepancy         `json:"discrepancies"`
	Limitations      []string              `json:"limitations"`
}

// ComparisonInput records the single verified input shared by both adapter runs.
type ComparisonInput struct {
	SHA256     string `json:"sha256"`
	ByteLength int64  `json:"byte_length"`
	Format     string `json:"format"`
	ObjectPath string `json:"object_path"`
}

// ComparisonRunRef references one adapter's independent run and evidence bundle.
type ComparisonRunRef struct {
	AdapterID            string             `json:"adapter_id"`
	AdapterVersion       string             `json:"adapter_version"`
	SDKVersion           string             `json:"sdk_version"`
	RunID                string             `json:"run_id"`
	RunState             domain.RunState    `json:"run_state"`
	RunOutcome           *domain.RunOutcome `json:"run_outcome"`
	ExecutionStatus      *string            `json:"execution_status"`
	DecodeStatus         *string            `json:"decode_status"`
	ProjectionSHA256     *string            `json:"projection_sha256"`
	BundleManifestSHA256 *string            `json:"bundle_manifest_sha256"`
	ErrorCode            *string            `json:"error_code"`
}

// FieldComparison records the comparison outcome for one JSON path.
type FieldComparison struct {
	Path    string `json:"path"`
	Status  string `json:"status"`
	GoValue any    `json:"go_value"`
	JSValue any    `json:"js_value"`
}

// Discrepancy records a concrete field mismatch between the two projections.
type Discrepancy struct {
	Path    string `json:"path"`
	GoValue any    `json:"go_value"`
	JSValue any    `json:"js_value"`
	Detail  string `json:"detail"`
}

// ComparisonWriteResult summarizes the persisted comparison artifacts.
type ComparisonWriteResult struct {
	JSONPath     string
	MarkdownPath string
	JSONBytes    []byte
	Report       *ComparisonReport
}

// ComparisonVerificationResult summarizes independent verification of a comparison report.
type ComparisonVerificationResult struct {
	ComparisonID string
	ReportSHA256 string
	VerifiedRuns []VerificationResult
}

func getComparisonSchema() (*jsonschema.Schema, error) {
	comparisonSchemaOnce.Do(func() {
		compiler := jsonschema.NewCompiler()
		compiler.AssertFormat()
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemas.ComparisonReportSchemaJSON))
		if err != nil {
			comparisonSchemaErr = fmt.Errorf("parse comparison schema: %w", err)
			return
		}
		if err := compiler.AddResource("comparison-report.schema.json", doc); err != nil {
			comparisonSchemaErr = fmt.Errorf("add comparison schema resource: %w", err)
			return
		}
		comparisonSchema, comparisonSchemaErr = compiler.Compile("comparison-report.schema.json")
	})
	return comparisonSchema, comparisonSchemaErr
}

// CompareProjections performs a deterministic, field-by-field comparison of every
// required field in LedgerSemanticProjection v1 without sorting or coercing values.
func CompareProjections(goProj, jsProj *adapter.LedgerSemanticProjection) (string, []FieldComparison, []Discrepancy) {
	if goProj == nil || jsProj == nil {
		return ComparisonStatusInconclusive, []FieldComparison{
			{Path: "$", Status: FieldUnavailable, GoValue: goProj, JSValue: jsProj},
		}, []Discrepancy{}
	}

	var fields []FieldComparison
	var diffs []Discrepancy

	compareScalar := func(path string, gv, jv any, equal bool) {
		if equal {
			fields = append(fields, FieldComparison{Path: path, Status: FieldMatch, GoValue: gv, JSValue: jv})
			return
		}
		fields = append(fields, FieldComparison{Path: path, Status: FieldMismatch, GoValue: gv, JSValue: jv})
		diffs = append(diffs, Discrepancy{
			Path:    path,
			GoValue: gv,
			JSValue: jv,
			Detail:  fmt.Sprintf("value mismatch at %s: go=%v js=%v", path, gv, jv),
		})
	}

	compareScalar("$.projection_version", goProj.ProjectionVersion, jsProj.ProjectionVersion,
		goProj.ProjectionVersion == jsProj.ProjectionVersion)
	compareScalar("$.xdr_type", goProj.XDRType, jsProj.XDRType,
		goProj.XDRType == jsProj.XDRType)
	compareScalar("$.outer_variant", goProj.OuterVariant, jsProj.OuterVariant,
		goProj.OuterVariant == jsProj.OuterVariant)

	compareScalar("$.ledger.sequence", goProj.Ledger.Sequence, jsProj.Ledger.Sequence,
		goProj.Ledger.Sequence == jsProj.Ledger.Sequence)
	compareScalar("$.ledger.protocol_version", goProj.Ledger.ProtocolVersion, jsProj.Ledger.ProtocolVersion,
		goProj.Ledger.ProtocolVersion == jsProj.Ledger.ProtocolVersion)
	compareScalar("$.ledger.close_time_unix", goProj.Ledger.CloseTimeUnix, jsProj.Ledger.CloseTimeUnix,
		goProj.Ledger.CloseTimeUnix == jsProj.Ledger.CloseTimeUnix)
	compareScalar("$.ledger.ledger_hash", goProj.Ledger.LedgerHash, jsProj.Ledger.LedgerHash,
		goProj.Ledger.LedgerHash == jsProj.Ledger.LedgerHash)
	compareScalar("$.ledger.previous_ledger_hash", goProj.Ledger.PreviousLedgerHash, jsProj.Ledger.PreviousLedgerHash,
		goProj.Ledger.PreviousLedgerHash == jsProj.Ledger.PreviousLedgerHash)

	compareScalar("$.transactions.total", goProj.Transactions.Total, jsProj.Transactions.Total,
		goProj.Transactions.Total == jsProj.Transactions.Total)
	compareScalar("$.transactions.successful", goProj.Transactions.Successful, jsProj.Transactions.Successful,
		goProj.Transactions.Successful == jsProj.Transactions.Successful)
	compareScalar("$.transactions.failed", goProj.Transactions.Failed, jsProj.Transactions.Failed,
		goProj.Transactions.Failed == jsProj.Transactions.Failed)
	compareScalar("$.transactions.hashes_truncated", goProj.Transactions.HashesTruncated, jsProj.Transactions.HashesTruncated,
		goProj.Transactions.HashesTruncated == jsProj.Transactions.HashesTruncated)

	// Compare hashes in exact processing order (never sort).
	maxLen := len(goProj.Transactions.Hashes)
	if len(jsProj.Transactions.Hashes) > maxLen {
		maxLen = len(jsProj.Transactions.Hashes)
	}
	for i := 0; i < maxLen; i++ {
		path := fmt.Sprintf("$.transactions.hashes[%d]", i)
		var gVal, jVal any
		hasG := i < len(goProj.Transactions.Hashes)
		hasJ := i < len(jsProj.Transactions.Hashes)
		if hasG {
			gVal = goProj.Transactions.Hashes[i]
		}
		if hasJ {
			jVal = jsProj.Transactions.Hashes[i]
		}
		compareScalar(path, gVal, jVal, hasG && hasJ && goProj.Transactions.Hashes[i] == jsProj.Transactions.Hashes[i])
	}

	if diffs == nil {
		diffs = []Discrepancy{}
	}
	if len(diffs) > 0 {
		return ComparisonStatusMismatch, fields, diffs
	}
	return ComparisonStatusMatch, fields, diffs
}

// DecodeAndValidateComparisonReport strictly decodes and validates a comparison JSON document.
func DecodeAndValidateComparisonReport(raw []byte) (*ComparisonReport, error) {
	if int64(len(raw)) > MaxManifestBytes {
		return nil, fmt.Errorf("%w: comparison report exceeds max %d bytes", ErrManifestInvalid, MaxManifestBytes)
	}
	sch, err := getComparisonSchema()
	if err != nil {
		return nil, err
	}
	var generic any
	gDec := json.NewDecoder(bytes.NewReader(raw))
	gDec.UseNumber()
	if err := gDec.Decode(&generic); err != nil {
		return nil, fmt.Errorf("%w: decode comparison JSON: %v", ErrManifestInvalid, err)
	}
	var extra any
	if err := gDec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("%w: trailing JSON in comparison report", ErrManifestInvalid)
	}
	if err := sch.Validate(generic); err != nil {
		return nil, fmt.Errorf("%w: comparison schema validation failed: %v", ErrManifestInvalid, err)
	}

	var report ComparisonReport
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&report); err != nil {
		return nil, fmt.Errorf("%w: decode comparison struct: %v", ErrManifestInvalid, err)
	}
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("%w: trailing JSON in comparison struct", ErrManifestInvalid)
	}

	if err := ValidateRunID(report.ComparisonID); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrManifestInvalid, err)
	}
	if _, err := time.Parse(time.RFC3339, report.CreatedAt); err != nil || !strings.HasSuffix(report.CreatedAt, "Z") {
		return nil, fmt.Errorf("%w: created_at must be UTC RFC 3339 ending in Z", ErrManifestInvalid)
	}
	return &report, nil
}

// WriteComparisonReport validates report safety, schema compliance, and referenced
// run bundles before exclusively writing <comparison_id>.json and <comparison_id>.md.
func WriteComparisonReport(outputDir string, report *ComparisonReport) (*ComparisonWriteResult, error) {
	if report == nil {
		return nil, fmt.Errorf("%w: comparison report must not be nil", ErrInvalidBundleInput)
	}
	if err := ValidateRunID(report.ComparisonID); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidBundleInput, err)
	}
	if err := corpus.ValidateObjectPath(report.Input.ObjectPath); err != nil {
		return nil, fmt.Errorf("%w: invalid input object_path: %v", ErrInvalidBundleInput, err)
	}
	if err := reportsafety.ValidateValue(report); err != nil {
		return nil, err
	}

	jsonBytes, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal comparison report: %w", err)
	}
	jsonBytes = append(jsonBytes, '\n')

	if _, err := DecodeAndValidateComparisonReport(jsonBytes); err != nil {
		return nil, err
	}

	cleanDir := filepath.Clean(strings.TrimSpace(outputDir))
	if err := verifyReferencedRuns(cleanDir, report); err != nil {
		return nil, err
	}

	mdBytes := renderComparisonMarkdown(report)

	root, err := os.OpenRoot(cleanDir)
	if err != nil {
		return nil, fmt.Errorf("open output directory %q: %w", cleanDir, err)
	}
	defer root.Close()

	jsonName := report.ComparisonID + ".json"
	mdName := report.ComparisonID + ".md"

	if err := writeExclusiveInRoot(root, jsonName, jsonBytes); err != nil {
		return nil, err
	}
	if err := writeExclusiveInRoot(root, mdName, mdBytes); err != nil {
		_ = root.Remove(jsonName)
		return nil, err
	}

	return &ComparisonWriteResult{
		JSONPath:     filepath.Join(cleanDir, jsonName),
		MarkdownPath: filepath.Join(cleanDir, mdName),
		JSONBytes:    jsonBytes,
		Report:       report,
	}, nil
}

// VerifyComparisonReport independently reads <comparison_id>.json, checks safety
// and schema compliance, and verifies all referenced run bundles and input bindings.
func VerifyComparisonReport(outputDir, comparisonID string) (*ComparisonVerificationResult, error) {
	if err := ValidateRunID(comparisonID); err != nil {
		return nil, err
	}
	cleanDir := filepath.Clean(strings.TrimSpace(outputDir))
	root, err := os.OpenRoot(cleanDir)
	if err != nil {
		return nil, fmt.Errorf("open output directory %q: %w", cleanDir, err)
	}
	defer root.Close()

	raw, err := readBoundedRegularFileInRoot(root, comparisonID+".json", MaxManifestBytes)
	if err != nil {
		return nil, fmt.Errorf("read comparison report: %w", err)
	}
	if err := reportsafety.ValidateJSON(raw); err != nil {
		return nil, err
	}
	schemaVer, r1, r2, err := DecodeAndValidateComparisonReportAny(raw)
	if err != nil {
		return nil, err
	}

	var (
		gotComparisonID string
		input           ComparisonInput
		runs            []ComparisonRunRef
	)
	switch schemaVer {
	case ComparisonSchemaVersion:
		gotComparisonID = r1.ComparisonID
		input = r1.Input
		runs = r1.Runs
	case ComparisonSchemaVersionV2:
		gotComparisonID = r2.ComparisonID
		input = r2.Input
		runs = r2.Runs
	default:
		return nil, fmt.Errorf("%w: unsupported comparison schema_version %q", ErrManifestInvalid, schemaVer)
	}

	if gotComparisonID != comparisonID {
		return nil, fmt.Errorf("%w: comparison_id %q does not match %q",
			ErrRunIDMismatch, gotComparisonID, comparisonID)
	}

	verifiedRuns, err := verifyReferencedRunRefs(cleanDir, input, runs, schemaVer == ComparisonSchemaVersionV2)
	if err != nil {
		return nil, err
	}

	sum, _ := ComputeSHA256(raw)
	return &ComparisonVerificationResult{
		ComparisonID: comparisonID,
		ReportSHA256: sum,
		VerifiedRuns: verifiedRuns,
	}, nil
}

func verifyReferencedRuns(cleanDir string, report *ComparisonReport) error {
	_, err := verifyReferencedRunRefs(cleanDir, report.Input, report.Runs, false)
	return err
}

func verifyReferencedRunRefs(cleanDir string, input ComparisonInput, runs []ComparisonRunRef, checkAdapterID bool) ([]VerificationResult, error) {
	if err := validateUniqueRunRefs(runs); err != nil {
		return nil, err
	}
	var verified []VerificationResult
	for _, r := range runs {
		if r.BundleManifestSHA256 == nil {
			if r.RunState == domain.RunStateCompleted {
				return nil, fmt.Errorf("%w: completed run %q (%s) is missing bundle_manifest_sha256",
					ErrInvalidBundleInput, r.RunID, r.AdapterID)
			}
			continue
		}
		vr, err := VerifyBundle(cleanDir, r.RunID)
		if err != nil {
			return nil, fmt.Errorf("verify referenced run bundle %q: %w", r.RunID, err)
		}
		if vr.ManifestSHA256 != *r.BundleManifestSHA256 {
			return nil, fmt.Errorf("%w: run %q manifest SHA-256 %s != comparison reference %s",
				ErrHashMismatch, r.RunID, vr.ManifestSHA256, *r.BundleManifestSHA256)
		}
		// Read referenced run manifest to verify shared input digest and byte length.
		mBytes, err := os.ReadFile(filepath.Join(cleanDir, r.RunID, ManifestFilename))
		if err != nil {
			return nil, fmt.Errorf("read referenced run manifest %q: %w", r.RunID, err)
		}
		m, err := DecodeAndValidateManifest(mBytes)
		if err != nil {
			return nil, fmt.Errorf("decode referenced run manifest %q: %w", r.RunID, err)
		}
		if checkAdapterID && m.Adapter.AdapterID != r.AdapterID {
			return nil, fmt.Errorf("%w: referenced run %q adapter_id %q != comparison reference %q",
				ErrInvalidBundleInput, r.RunID, m.Adapter.AdapterID, r.AdapterID)
		}
		if m.Input.SHA256 != input.SHA256 || m.Input.ByteLength != input.ByteLength {
			return nil, fmt.Errorf("%w: referenced run %q input (%s, %d) != comparison input (%s, %d)",
				ErrInvalidBundleInput, r.RunID, m.Input.SHA256, m.Input.ByteLength,
				input.SHA256, input.ByteLength)
		}
		verified = append(verified, *vr)
	}
	return verified, nil
}

func renderComparisonMarkdown(report *ComparisonReport) []byte {
	var b strings.Builder
	b.WriteString("# Stellar Integrity Workbench — Cross-SDK Comparison Report\n\n")
	fmt.Fprintf(&b, "- **Comparison ID:** %s\n", report.ComparisonID)
	fmt.Fprintf(&b, "- **Case ID:** %s\n", report.CaseID)
	fmt.Fprintf(&b, "- **Classification:** %s\n", report.Classification)
	fmt.Fprintf(&b, "- **Comparison Status:** %s\n", report.Status)
	fmt.Fprintf(&b, "- **Created At (UTC):** %s\n", report.CreatedAt)
	fmt.Fprintf(&b, "- **Input SHA-256:** %s\n", report.Input.SHA256)
	fmt.Fprintf(&b, "- **Input Byte Length:** %d\n\n", report.Input.ByteLength)

	b.WriteString("## Adapter Runs\n\n")
	b.WriteString("| Adapter | Version | SDK | Run ID | Run State | Execution | Decode | Projection SHA-256 |\n")
	b.WriteString("|---|---|---|---|---|---|---|---|\n")
	for _, r := range report.Runs {
		execSt := "unavailable"
		if r.ExecutionStatus != nil {
			execSt = *r.ExecutionStatus
		}
		decSt := "unavailable"
		if r.DecodeStatus != nil {
			decSt = *r.DecodeStatus
		}
		projHash := "unavailable"
		if r.ProjectionSHA256 != nil {
			projHash = *r.ProjectionSHA256
		}
		fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s | %s |\n",
			r.AdapterID, r.AdapterVersion, r.SDKVersion, r.RunID, r.RunState, execSt, decSt, projHash)
	}
	b.WriteString("\n## Discrepancies\n\n")
	if len(report.Discrepancies) == 0 {
		b.WriteString("None recorded.\n")
	} else {
		for _, d := range report.Discrepancies {
			fmt.Fprintf(&b, "- `%s`: go=`%v`, js=`%v` (%s)\n", d.Path, d.GoValue, d.JSValue, d.Detail)
		}
	}
	return []byte(b.String())
}
