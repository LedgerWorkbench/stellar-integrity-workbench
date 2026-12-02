// Package schemas contains and embeds the canonical JSON Schema definitions
// for Stellar Integrity Workbench.
package schemas

import _ "embed"

// CorpusManifestSchemaJSON contains the canonical JSON Schema (Draft 2020-12)
// for corpus manifest validation (schema version 1.0.0).
//
//go:embed corpus-manifest.schema.json
var CorpusManifestSchemaJSON []byte

// AdapterRequestSchemaJSON contains the canonical JSON Schema (Draft 2020-12)
// for adapter process protocol v1 request validation.
//
//go:embed adapter-request.schema.json
var AdapterRequestSchemaJSON []byte

// AdapterResultSchemaJSON contains the canonical JSON Schema (Draft 2020-12)
// for adapter process protocol v1 result validation.
//
//go:embed adapter-result.schema.json
var AdapterResultSchemaJSON []byte

// EvidenceBundleSchemaJSON contains the canonical JSON Schema (Draft 2020-12)
// for immutable evidence bundle manifest validation (schema version 1.0.0).
//
//go:embed evidence-bundle.schema.json
var EvidenceBundleSchemaJSON []byte

// ComparisonReportSchemaJSON contains the canonical JSON Schema (Draft 2020-12)
// for cross-SDK comparison report validation (schema version 1.0.0).
//
//go:embed comparison-report.schema.json
var ComparisonReportSchemaJSON []byte

// ComparisonReportV2SchemaJSON contains the canonical JSON Schema (Draft 2020-12)
// for adapter-neutral multi-way comparison report validation (schema version 2.0.0).
//
//go:embed comparison-report-v2.schema.json
var ComparisonReportV2SchemaJSON []byte

// OperationSemanticProjectionSchemaJSON contains the canonical JSON Schema (Draft 2020-12)
// for bounded operation-level semantic projection validation (ops-1).
//
//go:embed operation-semantic-projection.schema.json
var OperationSemanticProjectionSchemaJSON []byte
