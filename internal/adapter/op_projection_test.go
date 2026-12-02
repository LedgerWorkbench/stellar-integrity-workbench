package adapter_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"github.com/stellar/go-stellar-sdk/xdr"

	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/adapter"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/schemas"
)

func TestExhaustiveCanonicalEnumMappings(t *testing.T) {
	// 1. Every OperationType 0..26 in pinned go-stellar-sdk must map uniquely.
	seenOp := map[string]int32{}
	for code := int32(0); code <= 26; code++ {
		opType := xdr.OperationType(code)
		name, err := adapter.MapOperationType(opType)
		if err != nil {
			t.Fatalf("OperationType(%d) failed: %v", code, err)
		}
		if prev, dup := seenOp[name]; dup {
			t.Fatalf("duplicate OperationType name %q for %d and %d", name, prev, code)
		}
		seenOp[name] = code

		trName, err := adapter.MapOperationResultTrType(opType)
		if err != nil {
			t.Fatalf("OperationResultTr(%d) failed: %v", code, err)
		}
		if trName == "" {
			t.Fatalf("empty OperationResultTr name for %d", code)
		}
	}
	// Verify all OperationType values exported by go-stellar-sdk are covered.
	for code := range xdr.OperationTypeToStringMap {
		if _, err := adapter.MapOperationType(xdr.OperationType(code)); err != nil {
			t.Fatalf("SDK OperationType %d missing from CanonicalOperationTypes: %v", code, err)
		}
	}
	if _, err := adapter.MapOperationType(xdr.OperationType(99)); err == nil {
		t.Fatal("expected error for unknown OperationType 99")
	}
	if _, err := adapter.MapOperationResultTrType(xdr.OperationType(99)); err == nil {
		t.Fatal("expected error for unknown OperationResultTr 99")
	}

	// 2. Every OperationResultCode (-6..0).
	for code := int32(-6); code <= 0; code++ {
		if _, err := adapter.MapOperationResultCode(xdr.OperationResultCode(code)); err != nil {
			t.Fatalf("OperationResultCode(%d) failed: %v", code, err)
		}
	}
	if _, err := adapter.MapOperationResultCode(xdr.OperationResultCode(-99)); err == nil {
		t.Fatal("expected error for unknown OperationResultCode -99")
	}

	// 3. Every TransactionResultCode (-18..1).
	for code := int32(-18); code <= 1; code++ {
		if _, err := adapter.MapTransactionResultCode(xdr.TransactionResultCode(code)); err != nil {
			t.Fatalf("TransactionResultCode(%d) failed: %v", code, err)
		}
	}
	if _, err := adapter.MapTransactionResultCode(xdr.TransactionResultCode(-99)); err == nil {
		t.Fatal("expected error for unknown TransactionResultCode -99")
	}

	// 4. FormatOperationResultEntry for non-inner and inner results.
	gotNonInner, err := adapter.FormatOperationResultEntry(xdr.OperationResultCodeOpBadAuth, 0, 0)
	if err != nil || gotNonInner != "opBAD_AUTH" {
		t.Fatalf("FormatOperationResultEntry non-inner = (%q, %v)", gotNonInner, err)
	}
	gotInner, err := adapter.FormatOperationResultEntry(xdr.OperationResultCodeOpInner, xdr.OperationTypePayment, -2)
	if err != nil || gotInner != "opINNER:PAYMENT_RESULT:-2" {
		t.Fatalf("FormatOperationResultEntry inner = (%q, %v)", gotInner, err)
	}
}

func validSampleOpProjection() *adapter.OperationSemanticProjection {
	innerOK := "txSUCCESS"
	innerFail := "txBAD_AUTH"
	return &adapter.OperationSemanticProjection{
		ProjectionVersion: adapter.OperationProjectionVersion,
		XDRType:           adapter.InputFormatLedgerCloseMeta,
		OuterVariant:      2,
		Ledger: adapter.LedgerProjection{
			Sequence:           65695102,
			ProtocolVersion:    30,
			CloseTimeUnix:      1795761582,
			LedgerHash:         strings.Repeat("a", 64),
			PreviousLedgerHash: strings.Repeat("b", 64),
		},
		TxSetSummary: adapter.TxSetSummaryProjection{
			EnvelopeCount: 4,
			EnvelopeTypeCounts: adapter.EnvelopeTypeCounts{
				TxV0:    0,
				Tx:      1,
				FeeBump: 3,
			},
			OpTypeCounts: map[string]uint32{
				"PAYMENT": 3,
			},
			MuxedSourceCount: 1,
		},
		TxProcessing: []adapter.OperationTxProcessingEntry{
			{
				TxHash:            strings.Repeat("1", 64),
				TxResultCode:      "txFEE_BUMP_INNER_SUCCESS",
				HasInnerResult:    true,
				InnerTxResultCode: &innerOK,
				TxMetaVersion:     4,
				OpMetaCount:       1,
				OpResultCodes:     []string{"opINNER:PAYMENT_RESULT:0"},
			},
			{
				TxHash:            strings.Repeat("2", 64),
				TxResultCode:      "txFEE_BUMP_INNER_FAILED",
				HasInnerResult:    true,
				InnerTxResultCode: &innerFail,
				TxMetaVersion:     4,
				OpMetaCount:       0,
				OpResultCodes:     []string{},
			},
			{
				TxHash:            strings.Repeat("3", 64),
				TxResultCode:      "txBAD_AUTH",
				HasInnerResult:    false,
				InnerTxResultCode: nil,
				TxMetaVersion:     4,
				OpMetaCount:       0,
				OpResultCodes:     []string{},
			},
			{
				TxHash:            strings.Repeat("4", 64),
				TxResultCode:      "txSUCCESS",
				HasInnerResult:    false,
				InnerTxResultCode: nil,
				TxMetaVersion:     4,
				OpMetaCount:       2,
				OpResultCodes:     []string{"opINNER:PAYMENT_RESULT:0", "opINNER:SET_OPTIONS_RESULT:0"},
			},
		},
	}
}

func TestOperationProjectionContractAndFeeBumpRules(t *testing.T) {
	p := validSampleOpProjection()
	raw, err := adapter.CanonicalOperationProjectionJSON(p)
	if err != nil {
		t.Fatalf("CanonicalOperationProjectionJSON: %v", err)
	}
	parsed, err := adapter.ParseOperationSemanticProjection(raw)
	if err != nil {
		t.Fatalf("ParseOperationSemanticProjection: %v", err)
	}
	if len(parsed.TxProcessing) != 4 || parsed.TxProcessing[0].TxHash != strings.Repeat("1", 64) {
		t.Fatalf("ordering mismatch: %+v", parsed.TxProcessing)
	}

	h1, err := adapter.CanonicalOperationProjectionHash(p)
	if err != nil {
		t.Fatalf("CanonicalOperationProjectionHash: %v", err)
	}
	h2, _ := adapter.CanonicalOperationProjectionHash(parsed)
	if h1 != h2 {
		t.Fatalf("non-deterministic hash: %s vs %s", h1, h2)
	}

	// Empty arrays & op_type_counts={}
	emptyP := validSampleOpProjection()
	emptyP.TxSetSummary.EnvelopeCount = 0
	emptyP.TxSetSummary.EnvelopeTypeCounts = adapter.EnvelopeTypeCounts{}
	emptyP.TxSetSummary.OpTypeCounts = map[string]uint32{}
	emptyP.TxProcessing = []adapter.OperationTxProcessingEntry{}
	if err := adapter.ValidateOperationSemanticProjection(emptyP); err != nil {
		t.Fatalf("empty ops-1 should be valid: %v", err)
	}

	// Negative cases: fee-bump invariants, unknown fields, limits, truncation
	badInner := validSampleOpProjection()
	badInner.TxProcessing[0].HasInnerResult = false
	if err := adapter.ValidateOperationSemanticProjection(badInner); err == nil {
		t.Fatal("expected error when has_inner_result=false on txFEE_BUMP_INNER_SUCCESS")
	}

	badNullInner := validSampleOpProjection()
	badNullInner.TxProcessing[0].InnerTxResultCode = nil
	if err := adapter.ValidateOperationSemanticProjection(badNullInner); err == nil {
		t.Fatal("expected error when inner_tx_result_code=nil on has_inner_result=true")
	}

	strayInner := "txSUCCESS"
	badOrdinaryInner := validSampleOpProjection()
	badOrdinaryInner.TxProcessing[2].InnerTxResultCode = &strayInner
	if err := adapter.ValidateOperationSemanticProjection(badOrdinaryInner); err == nil {
		t.Fatal("expected error when inner_tx_result_code non-null on has_inner_result=false")
	}

	// Exceeding MaxProjectedOperationTxs (32) must fail, never silently truncate
	tooManyTxs := validSampleOpProjection()
	tooManyTxs.TxProcessing = make([]adapter.OperationTxProcessingEntry, adapter.MaxProjectedOperationTxs+1)
	for i := range tooManyTxs.TxProcessing {
		tooManyTxs.TxProcessing[i] = validSampleOpProjection().TxProcessing[3]
	}
	if err := adapter.ValidateOperationSemanticProjection(tooManyTxs); err == nil {
		t.Fatal("expected error when tx_processing exceeds MaxProjectedOperationTxs")
	}

	// Exceeding MaxProjectedOperationsTotal (200) must fail in both Validate and CanonicalJSON
	tooManyOps := validSampleOpProjection()
	tooManyOps.TxProcessing = make([]adapter.OperationTxProcessingEntry, 3)
	for i := range tooManyOps.TxProcessing {
		codes := make([]string, 67) // 3 * 67 = 201 > 200
		for j := range codes {
			codes[j] = "opINNER:PAYMENT_RESULT:0"
		}
		tooManyOps.TxProcessing[i] = adapter.OperationTxProcessingEntry{
			TxHash:        strings.Repeat("5", 64),
			TxResultCode:  "txSUCCESS",
			TxMetaVersion: 4,
			OpMetaCount:   67,
			OpResultCodes: codes,
		}
	}
	if err := adapter.ValidateOperationSemanticProjection(tooManyOps); err == nil {
		t.Fatal("expected error when total op_result_codes exceeds MaxProjectedOperationsTotal")
	}
	if _, err := adapter.CanonicalOperationProjectionJSON(tooManyOps); err == nil {
		t.Fatal("expected CanonicalOperationProjectionJSON error when total op_result_codes exceeds MaxProjectedOperationsTotal")
	}

	// Unknown JSON field rejected
	if _, err := adapter.ParseOperationSemanticProjection([]byte(`{"projection_version":"ops-1","extra":1}`)); err == nil {
		t.Fatal("expected error for unknown JSON field")
	}
}

func TestOperationProjectionAndRequestSchemas(t *testing.T) {
	// Compile operation-semantic-projection.schema.json
	c := jsonschema.NewCompiler()
	c.AssertFormat()
	doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemas.OperationSemanticProjectionSchemaJSON))
	if err != nil {
		t.Fatalf("unmarshal ops schema: %v", err)
	}
	if err := c.AddResource("operation-semantic-projection.schema.json", doc); err != nil {
		t.Fatalf("add ops schema: %v", err)
	}
	opsSchema, err := c.Compile("operation-semantic-projection.schema.json")
	if err != nil {
		t.Fatalf("compile ops schema: %v", err)
	}

	raw, err := adapter.CanonicalOperationProjectionJSON(validSampleOpProjection())
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var inst any
	if err := json.Unmarshal(raw, &inst); err != nil {
		t.Fatalf("unmarshal instance: %v", err)
	}
	if err := opsSchema.Validate(inst); err != nil {
		t.Fatalf("valid ops-1 projection failed schema validation: %v", err)
	}

	// Negative schema test: unknown field rejected
	var badInst map[string]any
	_ = json.Unmarshal(raw, &badInst)
	badInst["unexpected"] = true
	if err := opsSchema.Validate(badInst); err == nil {
		t.Fatal("expected schema failure for additionalProperties")
	}

	// Request schema: accept decode_ledger_meta and decode_ledger_operations; reject unknown
	reqC := jsonschema.NewCompiler()
	reqC.AssertFormat()
	reqDoc, err := jsonschema.UnmarshalJSON(bytes.NewReader(schemas.AdapterRequestSchemaJSON))
	if err != nil {
		t.Fatalf("unmarshal req schema: %v", err)
	}
	if err := reqC.AddResource("adapter-request.schema.json", reqDoc); err != nil {
		t.Fatalf("add req schema: %v", err)
	}
	reqSchema, err := reqC.Compile("adapter-request.schema.json")
	if err != nil {
		t.Fatalf("compile req schema: %v", err)
	}

	for _, op := range []string{adapter.OperationDecodeLedgerMeta, adapter.OperationDecodeLedgerOperations} {
		req := adapter.Request{
			SchemaVersion: adapter.ProtocolVersion,
			RunID:         "run_1",
			CaseID:        "case_1",
			Operation:     op,
			InputPath:     "/tmp/input.xdr",
			InputFormat:   adapter.InputFormatLedgerCloseMeta,
			InputSHA256:   strings.Repeat("a", 64),
			Target: adapter.RequestTarget{
				AdapterID:      adapter.AdapterIDGoIngest,
				AdapterVersion: "dev",
				SDKVersion:     "v0.9.0",
			},
			Limits: adapter.RequestLimits{
				TimeoutMs:      10000,
				MaxInputBytes:  1048576,
				MaxOutputBytes: 1048576,
			},
		}
		if err := adapter.ValidateRequest(&req); err != nil {
			t.Fatalf("ValidateRequest(%q): %v", op, err)
		}
		b, _ := json.Marshal(req)
		var m any
		_ = json.Unmarshal(b, &m)
		if err := reqSchema.Validate(m); err != nil {
			t.Fatalf("request schema failed for %q: %v", op, err)
		}
	}

	badReq := map[string]any{
		"schema_version": "1",
		"run_id":         "run_1",
		"case_id":        "case_1",
		"operation":      "decode_unknown",
		"input_path":     "/tmp/input.xdr",
		"input_format":   "LedgerCloseMeta",
		"input_sha256":   strings.Repeat("a", 64),
		"target":         map[string]any{"adapter_id": "go-ingest", "adapter_version": "dev", "sdk_version": "v0.9.0"},
		"limits":         map[string]any{"timeout_ms": 1000, "max_input_bytes": 1024, "max_output_bytes": 1024},
	}
	if err := reqSchema.Validate(badReq); err == nil {
		t.Fatal("expected request schema to reject unknown operation")
	}
}
