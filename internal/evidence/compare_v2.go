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
	// ComparisonSchemaVersionV2 is the adapter-neutral multi-way comparison schema version.
	ComparisonSchemaVersionV2 = "2.0.0"

	// MinComparisonAdapters and MaxComparisonAdapters bound multi-way comparisons.
	MinComparisonAdapters = 2
	MaxComparisonAdapters = 8
)

var (
	comparisonV2SchemaOnce sync.Once
	comparisonV2Schema     *jsonschema.Schema
	comparisonV2SchemaErr  error
)

// ComparisonContext identifies the trusted worker operation and expected projection contract.
type ComparisonContext struct {
	Operation         string `json:"operation"`
	ProjectionVersion string `json:"projection_version"`
}

// ComparisonReportV2 is the adapter-neutral multi-way cross-SDK comparison record (v2.0.0).
type ComparisonReportV2 struct {
	SchemaVersion     string                 `json:"schema_version"`
	ComparisonID      string                 `json:"comparison_id"`
	CaseID            string                 `json:"case_id"`
	Classification    domain.Classification  `json:"classification"`
	CreatedAt         string                 `json:"created_at"`
	Status            string                 `json:"status"`
	ComparisonContext *ComparisonContext     `json:"comparison_context,omitempty"`
	Input             ComparisonInput        `json:"input"`
	Runs              []ComparisonRunRef     `json:"runs"`
	FieldComparisons  []MultiFieldComparison `json:"field_comparisons"`
	Discrepancies     []MultiDiscrepancy     `json:"discrepancies"`
	Limitations       []string               `json:"limitations"`
}

// MultiFieldComparison records adapter-keyed values for one projection JSON path.
type MultiFieldComparison struct {
	Path   string         `json:"path"`
	Status string         `json:"status"`
	Values map[string]any `json:"values"`
}

// DisagreementGroup groups adapters that produced the same value for a disagreeing field.
type DisagreementGroup struct {
	Value    any      `json:"value"`
	Adapters []string `json:"adapters"`
}

// MultiDiscrepancy records a field disagreement across two or more adapters.
type MultiDiscrepancy struct {
	Path   string              `json:"path"`
	Values map[string]any      `json:"values"`
	Groups []DisagreementGroup `json:"groups"`
	Detail string              `json:"detail"`
}

// AdapterProjectionInput pairs an allowlisted adapter ID with its decoded projection.
type AdapterProjectionInput struct {
	AdapterID  string
	Projection *adapter.LedgerSemanticProjection
}

// ComparisonV2WriteResult summarizes persisted v2.0.0 comparison artifacts.
type ComparisonV2WriteResult struct {
	JSONPath     string
	MarkdownPath string
	JSONBytes    []byte
	Report       *ComparisonReportV2
}

func getComparisonV2Schema() (*jsonschema.Schema, error) {
	comparisonV2SchemaOnce.Do(func() {
		compiler := jsonschema.NewCompiler()
		compiler.AssertFormat()
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemas.ComparisonReportV2SchemaJSON))
		if err != nil {
			comparisonV2SchemaErr = fmt.Errorf("parse comparison v2 schema: %w", err)
			return
		}
		if err := compiler.AddResource("comparison-report-v2.schema.json", doc); err != nil {
			comparisonV2SchemaErr = fmt.Errorf("add comparison v2 schema resource: %w", err)
			return
		}
		comparisonV2Schema, comparisonV2SchemaErr = compiler.Compile("comparison-report-v2.schema.json")
	})
	return comparisonV2Schema, comparisonV2SchemaErr
}

// CompareProjectionsMulti performs a deterministic, adapter-neutral field-by-field
// comparison across 2 to 8 LedgerSemanticProjection v1 results without sorting hashes
// or coercing types.
func CompareProjectionsMulti(inputs []AdapterProjectionInput) (string, []MultiFieldComparison, []MultiDiscrepancy, error) {
	if len(inputs) < MinComparisonAdapters || len(inputs) > MaxComparisonAdapters {
		return "", nil, nil, fmt.Errorf("%w: adapter count %d must be between %d and %d",
			ErrInvalidBundleInput, len(inputs), MinComparisonAdapters, MaxComparisonAdapters)
	}

	seen := make(map[string]struct{}, len(inputs))
	for _, in := range inputs {
		id := strings.TrimSpace(in.AdapterID)
		if id == "" {
			return "", nil, nil, fmt.Errorf("%w: adapter_id must not be empty", ErrInvalidBundleInput)
		}
		if _, dup := seen[id]; dup {
			return "", nil, nil, fmt.Errorf("%w: duplicate adapter_id %q", ErrInvalidBundleInput, id)
		}
		seen[id] = struct{}{}
	}

	for _, in := range inputs {
		if in.Projection == nil {
			vals := make(map[string]any, len(inputs))
			for _, item := range inputs {
				vals[item.AdapterID] = item.Projection
			}
			return ComparisonStatusInconclusive, []MultiFieldComparison{
				{Path: "$", Status: FieldUnavailable, Values: vals},
			}, []MultiDiscrepancy{}, nil
		}
	}

	var fields []MultiFieldComparison
	var diffs []MultiDiscrepancy

	compareField := func(path string, extract func(*adapter.LedgerSemanticProjection) any) {
		vals := make(map[string]any, len(inputs))
		type groupBucket struct {
			key   string
			value any
			ids   []string
		}
		var buckets []groupBucket
		bucketIdx := make(map[string]int, len(inputs))

		for _, in := range inputs {
			v := extract(in.Projection)
			vals[in.AdapterID] = v
			kb, _ := json.Marshal(v)
			k := string(kb)
			if idx, ok := bucketIdx[k]; ok {
				buckets[idx].ids = append(buckets[idx].ids, in.AdapterID)
			} else {
				bucketIdx[k] = len(buckets)
				buckets = append(buckets, groupBucket{
					key:   k,
					value: v,
					ids:   []string{in.AdapterID},
				})
			}
		}

		if len(buckets) == 1 {
			fields = append(fields, MultiFieldComparison{
				Path:   path,
				Status: FieldMatch,
				Values: vals,
			})
			return
		}

		groups := make([]DisagreementGroup, 0, len(buckets))
		parts := make([]string, 0, len(buckets))
		for _, b := range buckets {
			groups = append(groups, DisagreementGroup{
				Value:    b.value,
				Adapters: b.ids,
			})
			parts = append(parts, fmt.Sprintf("%s=%v", strings.Join(b.ids, ","), b.value))
		}

		fields = append(fields, MultiFieldComparison{
			Path:   path,
			Status: FieldMismatch,
			Values: vals,
		})
		diffs = append(diffs, MultiDiscrepancy{
			Path:   path,
			Values: vals,
			Groups: groups,
			Detail: fmt.Sprintf("value mismatch at %s: %s", path, strings.Join(parts, "; ")),
		})
	}

	compareField("$.projection_version", func(p *adapter.LedgerSemanticProjection) any { return p.ProjectionVersion })
	compareField("$.xdr_type", func(p *adapter.LedgerSemanticProjection) any { return p.XDRType })
	compareField("$.outer_variant", func(p *adapter.LedgerSemanticProjection) any { return p.OuterVariant })

	compareField("$.ledger.sequence", func(p *adapter.LedgerSemanticProjection) any { return p.Ledger.Sequence })
	compareField("$.ledger.protocol_version", func(p *adapter.LedgerSemanticProjection) any { return p.Ledger.ProtocolVersion })
	compareField("$.ledger.close_time_unix", func(p *adapter.LedgerSemanticProjection) any { return p.Ledger.CloseTimeUnix })
	compareField("$.ledger.ledger_hash", func(p *adapter.LedgerSemanticProjection) any { return p.Ledger.LedgerHash })
	compareField("$.ledger.previous_ledger_hash", func(p *adapter.LedgerSemanticProjection) any { return p.Ledger.PreviousLedgerHash })

	compareField("$.transactions.total", func(p *adapter.LedgerSemanticProjection) any { return p.Transactions.Total })
	compareField("$.transactions.successful", func(p *adapter.LedgerSemanticProjection) any { return p.Transactions.Successful })
	compareField("$.transactions.failed", func(p *adapter.LedgerSemanticProjection) any { return p.Transactions.Failed })
	compareField("$.transactions.hashes_truncated", func(p *adapter.LedgerSemanticProjection) any { return p.Transactions.HashesTruncated })

	maxLen := 0
	for _, in := range inputs {
		if len(in.Projection.Transactions.Hashes) > maxLen {
			maxLen = len(in.Projection.Transactions.Hashes)
		}
	}
	for i := 0; i < maxLen; i++ {
		idx := i
		compareField(fmt.Sprintf("$.transactions.hashes[%d]", idx), func(p *adapter.LedgerSemanticProjection) any {
			if idx < len(p.Transactions.Hashes) {
				return p.Transactions.Hashes[idx]
			}
			return nil
		})
	}

	if diffs == nil {
		diffs = []MultiDiscrepancy{}
	}
	if len(diffs) > 0 {
		return ComparisonStatusMismatch, fields, diffs, nil
	}
	return ComparisonStatusMatch, fields, diffs, nil
}

// DecodeAndValidateComparisonReportAny dispatches strict schema & structural validation
// based on schema_version ("1.0.0" vs "2.0.0").
func DecodeAndValidateComparisonReportAny(raw []byte) (string, *ComparisonReport, *ComparisonReportV2, error) {
	if int64(len(raw)) > MaxManifestBytes {
		return "", nil, nil, fmt.Errorf("%w: comparison report exceeds max %d bytes", ErrManifestInvalid, MaxManifestBytes)
	}
	var header struct {
		SchemaVersion string `json:"schema_version"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	if err := dec.Decode(&header); err != nil {
		return "", nil, nil, fmt.Errorf("%w: decode comparison schema_version: %v", ErrManifestInvalid, err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return "", nil, nil, fmt.Errorf("%w: trailing JSON in comparison report", ErrManifestInvalid)
	}

	switch header.SchemaVersion {
	case ComparisonSchemaVersion:
		r1, err := DecodeAndValidateComparisonReport(raw)
		if err != nil {
			return "", nil, nil, err
		}
		return ComparisonSchemaVersion, r1, nil, nil
	case ComparisonSchemaVersionV2:
		r2, err := DecodeAndValidateComparisonReportV2(raw)
		if err != nil {
			return "", nil, nil, err
		}
		return ComparisonSchemaVersionV2, nil, r2, nil
	default:
		return "", nil, nil, fmt.Errorf("%w: unsupported comparison schema_version %q", ErrManifestInvalid, header.SchemaVersion)
	}
}

// DecodeAndValidateComparisonReportV2 strictly decodes and validates a v2.0.0 comparison JSON document.
func DecodeAndValidateComparisonReportV2(raw []byte) (*ComparisonReportV2, error) {
	if int64(len(raw)) > MaxManifestBytes {
		return nil, fmt.Errorf("%w: comparison report exceeds max %d bytes", ErrManifestInvalid, MaxManifestBytes)
	}
	sch, err := getComparisonV2Schema()
	if err != nil {
		return nil, err
	}
	var generic any
	gDec := json.NewDecoder(bytes.NewReader(raw))
	gDec.UseNumber()
	if err := gDec.Decode(&generic); err != nil {
		return nil, fmt.Errorf("%w: decode comparison v2 JSON: %v", ErrManifestInvalid, err)
	}
	var extra any
	if err := gDec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("%w: trailing JSON in comparison v2 report", ErrManifestInvalid)
	}
	if err := sch.Validate(generic); err != nil {
		return nil, fmt.Errorf("%w: comparison v2 schema validation failed: %v", ErrManifestInvalid, err)
	}

	var report ComparisonReportV2
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&report); err != nil {
		return nil, fmt.Errorf("%w: decode comparison v2 struct: %v", ErrManifestInvalid, err)
	}
	if err := dec.Decode(&extra); err != io.EOF {
		return nil, fmt.Errorf("%w: trailing JSON in comparison v2 struct", ErrManifestInvalid)
	}

	if err := ValidateRunID(report.ComparisonID); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrManifestInvalid, err)
	}
	if _, err := time.Parse(time.RFC3339, report.CreatedAt); err != nil || !strings.HasSuffix(report.CreatedAt, "Z") {
		return nil, fmt.Errorf("%w: created_at must be UTC RFC 3339 ending in Z", ErrManifestInvalid)
	}

	if err := validateUniqueRunRefs(report.Runs); err != nil {
		return nil, err
	}
	if err := validateComparisonContext(report.ComparisonContext); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrManifestInvalid, err)
	}
	return &report, nil
}

func validateComparisonContext(ctx *ComparisonContext) error {
	if ctx == nil {
		return nil
	}
	switch ctx.Operation {
	case adapter.OperationDecodeLedgerMeta:
		if ctx.ProjectionVersion != adapter.ProjectionVersion {
			return fmt.Errorf("comparison_context.projection_version %q invalid for operation %q (expected %q)",
				ctx.ProjectionVersion, ctx.Operation, adapter.ProjectionVersion)
		}
	case adapter.OperationDecodeLedgerOperations:
		if ctx.ProjectionVersion != adapter.OperationProjectionVersion {
			return fmt.Errorf("comparison_context.projection_version %q invalid for operation %q (expected %q)",
				ctx.ProjectionVersion, ctx.Operation, adapter.OperationProjectionVersion)
		}
	default:
		return fmt.Errorf("unsupported comparison_context.operation %q", ctx.Operation)
	}
	return nil
}

func validateUniqueRunRefs(runs []ComparisonRunRef) error {
	seenAdapters := make(map[string]struct{}, len(runs))
	seenRuns := make(map[string]struct{}, len(runs))
	for _, r := range runs {
		if _, dup := seenAdapters[r.AdapterID]; dup {
			return fmt.Errorf("%w: duplicate adapter_id %q in comparison runs", ErrManifestInvalid, r.AdapterID)
		}
		seenAdapters[r.AdapterID] = struct{}{}

		if _, dup := seenRuns[r.RunID]; dup {
			return fmt.Errorf("%w: duplicate run_id %q in comparison runs", ErrManifestInvalid, r.RunID)
		}
		seenRuns[r.RunID] = struct{}{}
	}
	return nil
}

// WriteComparisonReportV2 validates report safety, schema compliance, and all referenced
// run bundles before exclusively writing <comparison_id>.json and <comparison_id>.md.
func WriteComparisonReportV2(outputDir string, report *ComparisonReportV2) (*ComparisonV2WriteResult, error) {
	if report == nil {
		return nil, fmt.Errorf("%w: comparison report must not be nil", ErrInvalidBundleInput)
	}
	if err := ValidateRunID(report.ComparisonID); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidBundleInput, err)
	}
	if err := corpus.ValidateObjectPath(report.Input.ObjectPath); err != nil {
		return nil, fmt.Errorf("%w: invalid input object_path: %v", ErrInvalidBundleInput, err)
	}
	if report.ComparisonContext == nil {
		return nil, fmt.Errorf("%w: comparison_context is required", ErrInvalidBundleInput)
	}
	if err := validateComparisonContext(report.ComparisonContext); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidBundleInput, err)
	}
	if err := reportsafety.ValidateValue(report); err != nil {
		return nil, err
	}

	jsonBytes, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshal comparison v2 report: %w", err)
	}
	jsonBytes = append(jsonBytes, '\n')

	if _, err := DecodeAndValidateComparisonReportV2(jsonBytes); err != nil {
		return nil, err
	}

	cleanDir := filepath.Clean(strings.TrimSpace(outputDir))
	if _, err := verifyReferencedRunRefs(cleanDir, report.Input, report.Runs, true); err != nil {
		return nil, err
	}

	mdBytes := renderComparisonV2Markdown(report)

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

	return &ComparisonV2WriteResult{
		JSONPath:     filepath.Join(cleanDir, jsonName),
		MarkdownPath: filepath.Join(cleanDir, mdName),
		JSONBytes:    jsonBytes,
		Report:       report,
	}, nil
}

func renderComparisonV2Markdown(report *ComparisonReportV2) []byte {
	var b strings.Builder
	b.WriteString("# Stellar Integrity Workbench — Multi-Way Cross-SDK Comparison Report (v2.0.0)\n\n")
	fmt.Fprintf(&b, "- **Comparison ID:** %s\n", report.ComparisonID)
	fmt.Fprintf(&b, "- **Case ID:** %s\n", report.CaseID)
	fmt.Fprintf(&b, "- **Classification:** %s\n", report.Classification)
	fmt.Fprintf(&b, "- **Comparison Status:** %s\n", report.Status)
	if report.ComparisonContext != nil {
		fmt.Fprintf(&b, "- **Operation:** %s\n", report.ComparisonContext.Operation)
		fmt.Fprintf(&b, "- **Projection Version:** %s\n", report.ComparisonContext.ProjectionVersion)
	}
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
			fmt.Fprintf(&b, "- `%s`: %s\n", d.Path, d.Detail)
		}
	}
	return []byte(b.String())
}
