package evidence_test

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/adapter"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/domain"
	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/evidence"
)

func buildFullOpProjection(txCount, opsPerTx int, opCode string, txResCode string, innerCode *string, allOpTypes bool, variantIdx int) *adapter.OperationSemanticProjection {
	opCounts := map[string]uint32{}
	if allOpTypes {
		for _, name := range adapter.CanonicalOperationTypes {
			opCounts[name] = uint32(10 + variantIdx)
		}
	} else if txCount > 0 && opsPerTx > 0 {
		opCounts["BEGIN_SPONSORING_FUTURE_RESERVES"] = uint32(txCount * opsPerTx)
	}

	txs := make([]adapter.OperationTxProcessingEntry, txCount)
	for i := 0; i < txCount; i++ {
		codes := make([]string, opsPerTx)
		for j := 0; j < opsPerTx; j++ {
			codes[j] = opCode
		}
		txs[i] = adapter.OperationTxProcessingEntry{
			TxHash:            fmt.Sprintf("%064x", variantIdx*10000+i+1),
			TxResultCode:      txResCode,
			HasInnerResult:    innerCode != nil,
			InnerTxResultCode: innerCode,
			TxMetaVersion:     int32((variantIdx + i) % 5),
			OpMetaCount:       uint32(opsPerTx + variantIdx),
			OpResultCodes:     codes,
		}
	}

	return &adapter.OperationSemanticProjection{
		ProjectionVersion: adapter.OperationProjectionVersion,
		XDRType:           adapter.InputFormatLedgerCloseMeta,
		OuterVariant:      int32(variantIdx % 3),
		Ledger: adapter.LedgerProjection{
			Sequence:           uint32(65695102 + variantIdx),
			ProtocolVersion:    uint32(30 + variantIdx),
			CloseTimeUnix:      int64(1795761582 + variantIdx),
			LedgerHash:         fmt.Sprintf("%064x", 1000+variantIdx),
			PreviousLedgerHash: fmt.Sprintf("%064x", 2000+variantIdx),
		},
		TxSetSummary: adapter.TxSetSummaryProjection{
			EnvelopeCount: uint32(txCount + 2),
			EnvelopeTypeCounts: adapter.EnvelopeTypeCounts{
				TxV0:    1,
				Tx:      uint32(txCount),
				FeeBump: 1,
			},
			OpTypeCounts:     opCounts,
			MuxedSourceCount: uint32(variantIdx + 1),
		},
		TxProcessing: txs,
	}
}

// buildFaithfulOpsComparisonReportV2 constructs a ComparisonReportV2 using the exact
// grouping, DisagreementGroup, Detail formatting, JSON indentation, trailing newline,
// and DecodeAndValidateComparisonReportV2 validation used by production WriteComparisonReportV2.
//
// Note: CompareProjectionsMulti currently accepts LedgerSemanticProjection v1; this helper
// faithfully models the ops-1 comparison structure for Unit 2 budget verification and is not
// a production ops-1 comparison integration test (which belongs to Unit 6).
func buildFaithfulOpsComparisonReportV2(projs []*adapter.OperationSemanticProjection, adapterIDs []string) ([]byte, int, int, error) {
	var fields []evidence.MultiFieldComparison
	var diffs []evidence.MultiDiscrepancy

	compareLeaf := func(path string, extract func(*adapter.OperationSemanticProjection) any) {
		vals := make(map[string]any, len(adapterIDs))
		type groupBucket struct {
			key   string
			value any
			ids   []string
		}
		var buckets []groupBucket
		bucketIdx := make(map[string]int, len(adapterIDs))

		for idx, id := range adapterIDs {
			v := extract(projs[idx])
			vals[id] = v
			kb, _ := json.Marshal(v)
			k := string(kb)
			if bIdx, ok := bucketIdx[k]; ok {
				buckets[bIdx].ids = append(buckets[bIdx].ids, id)
			} else {
				bucketIdx[k] = len(buckets)
				buckets = append(buckets, groupBucket{key: k, value: v, ids: []string{id}})
			}
		}

		if len(buckets) == 1 {
			fields = append(fields, evidence.MultiFieldComparison{
				Path:   path,
				Status: evidence.FieldMatch,
				Values: vals,
			})
			return
		}

		groups := make([]evidence.DisagreementGroup, 0, len(buckets))
		parts := make([]string, 0, len(buckets))
		for _, b := range buckets {
			groups = append(groups, evidence.DisagreementGroup{
				Value:    b.value,
				Adapters: b.ids,
			})
			parts = append(parts, fmt.Sprintf("%s=%v", strings.Join(b.ids, ","), b.value))
		}
		fields = append(fields, evidence.MultiFieldComparison{
			Path:   path,
			Status: evidence.FieldMismatch,
			Values: vals,
		})
		diffs = append(diffs, evidence.MultiDiscrepancy{
			Path:   path,
			Values: vals,
			Groups: groups,
			Detail: fmt.Sprintf("value mismatch at %s: %s", path, strings.Join(parts, "; ")),
		})
	}

	// Top-level & ledger leaves
	compareLeaf("$.projection_version", func(p *adapter.OperationSemanticProjection) any { return p.ProjectionVersion })
	compareLeaf("$.xdr_type", func(p *adapter.OperationSemanticProjection) any { return p.XDRType })
	compareLeaf("$.outer_variant", func(p *adapter.OperationSemanticProjection) any { return p.OuterVariant })
	compareLeaf("$.ledger.sequence", func(p *adapter.OperationSemanticProjection) any { return p.Ledger.Sequence })
	compareLeaf("$.ledger.protocol_version", func(p *adapter.OperationSemanticProjection) any { return p.Ledger.ProtocolVersion })
	compareLeaf("$.ledger.close_time_unix", func(p *adapter.OperationSemanticProjection) any { return p.Ledger.CloseTimeUnix })
	compareLeaf("$.ledger.ledger_hash", func(p *adapter.OperationSemanticProjection) any { return p.Ledger.LedgerHash })
	compareLeaf("$.ledger.previous_ledger_hash", func(p *adapter.OperationSemanticProjection) any { return p.Ledger.PreviousLedgerHash })

	// tx_set_summary leaves
	compareLeaf("$.tx_set_summary.envelope_count", func(p *adapter.OperationSemanticProjection) any { return p.TxSetSummary.EnvelopeCount })
	compareLeaf("$.tx_set_summary.envelope_type_counts.tx_v0", func(p *adapter.OperationSemanticProjection) any { return p.TxSetSummary.EnvelopeTypeCounts.TxV0 })
	compareLeaf("$.tx_set_summary.envelope_type_counts.tx", func(p *adapter.OperationSemanticProjection) any { return p.TxSetSummary.EnvelopeTypeCounts.Tx })
	compareLeaf("$.tx_set_summary.envelope_type_counts.fee_bump", func(p *adapter.OperationSemanticProjection) any { return p.TxSetSummary.EnvelopeTypeCounts.FeeBump })
	compareLeaf("$.tx_set_summary.muxed_source_count", func(p *adapter.OperationSemanticProjection) any { return p.TxSetSummary.MuxedSourceCount })

	opKeySet := map[string]struct{}{}
	for _, p := range projs {
		for k := range p.TxSetSummary.OpTypeCounts {
			opKeySet[k] = struct{}{}
		}
	}
	opKeys := make([]string, 0, len(opKeySet))
	for k := range opKeySet {
		opKeys = append(opKeys, k)
	}
	sort.Strings(opKeys)
	for _, k := range opKeys {
		opKey := k
		compareLeaf(fmt.Sprintf("$.tx_set_summary.op_type_counts.%s", opKey), func(p *adapter.OperationSemanticProjection) any {
			return p.TxSetSummary.OpTypeCounts[opKey]
		})
	}

	// tx_processing[i] leaves
	maxTxs := 0
	for _, p := range projs {
		if len(p.TxProcessing) > maxTxs {
			maxTxs = len(p.TxProcessing)
		}
	}
	for i := 0; i < maxTxs; i++ {
		idx := i
		compareLeaf(fmt.Sprintf("$.tx_processing[%d].tx_hash", idx), func(p *adapter.OperationSemanticProjection) any { return p.TxProcessing[idx].TxHash })
		compareLeaf(fmt.Sprintf("$.tx_processing[%d].tx_result_code", idx), func(p *adapter.OperationSemanticProjection) any { return p.TxProcessing[idx].TxResultCode })
		compareLeaf(fmt.Sprintf("$.tx_processing[%d].has_inner_result", idx), func(p *adapter.OperationSemanticProjection) any { return p.TxProcessing[idx].HasInnerResult })
		compareLeaf(fmt.Sprintf("$.tx_processing[%d].inner_tx_result_code", idx), func(p *adapter.OperationSemanticProjection) any { return p.TxProcessing[idx].InnerTxResultCode })
		compareLeaf(fmt.Sprintf("$.tx_processing[%d].tx_meta_version", idx), func(p *adapter.OperationSemanticProjection) any { return p.TxProcessing[idx].TxMetaVersion })
		compareLeaf(fmt.Sprintf("$.tx_processing[%d].op_meta_count", idx), func(p *adapter.OperationSemanticProjection) any { return p.TxProcessing[idx].OpMetaCount })
		for j := range projs[0].TxProcessing[idx].OpResultCodes {
			opIdx := j
			compareLeaf(fmt.Sprintf("$.tx_processing[%d].op_result_codes[%d]", idx, opIdx), func(p *adapter.OperationSemanticProjection) any {
				return p.TxProcessing[idx].OpResultCodes[opIdx]
			})
		}
	}

	if diffs == nil {
		diffs = []evidence.MultiDiscrepancy{}
	}
	status := evidence.ComparisonStatusMatch
	if len(diffs) > 0 {
		status = evidence.ComparisonStatusMismatch
	}

	runs := make([]evidence.ComparisonRunRef, len(adapterIDs))
	outcomePass := domain.RunOutcomePass
	execCompleted := adapter.ExecutionStatusCompleted
	decodeOK := adapter.DecodeStatusSuccess
	projHash := strings.Repeat("c", 64)
	manHash := strings.Repeat("e", 64)
	for i, id := range adapterIDs {
		runs[i] = evidence.ComparisonRunRef{
			AdapterID:            id,
			AdapterVersion:       "0.1.0",
			SDKVersion:           "1.0.0",
			RunID:                fmt.Sprintf("run_%02d_%s", i+1, id),
			RunState:             domain.RunStateCompleted,
			RunOutcome:           &outcomePass,
			ExecutionStatus:      &execCompleted,
			DecodeStatus:         &decodeOK,
			ProjectionSHA256:     &projHash,
			BundleManifestSHA256: &manHash,
		}
	}

	report := evidence.ComparisonReportV2{
		SchemaVersion:  evidence.ComparisonSchemaVersionV2,
		ComparisonID:   "cmp_ops1_budget_verification_0001",
		CaseID:         "case_pubnet_ops1_budget",
		Classification: domain.ClassificationHistoricalRegression,
		CreatedAt:      "2026-12-03T00:00:00Z",
		Status:         status,
		Input: evidence.ComparisonInput{
			ObjectPath: "ledgers/pubnet/lcm_65695102.xdr",
			Format:     adapter.InputFormatLedgerCloseMeta,
			SHA256:     strings.Repeat("d", 64),
			ByteLength: 1653776,
		},
		Runs:             runs,
		FieldComparisons: fields,
		Discrepancies:    diffs,
		Limitations:      []string{"bounded ops-1 budget verification"},
	}

	raw, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return nil, 0, 0, err
	}
	raw = append(raw, '\n')
	_, valErr := evidence.DecodeAndValidateComparisonReportV2(raw)
	return raw, len(fields), len(diffs), valErr
}

func TestOperationBudgetMeasurements(t *testing.T) {
	innerLong := "txBAD_MIN_SEQ_AGE_OR_GAP"
	longOp := "opINNER:BEGIN_SPONSORING_FUTURE_RESERVES_RESULT:-1"
	shortOp := "opINNER:PAYMENT_RESULT:0"

	// 1-6: Projection size measurements
	projCases := []struct {
		name      string
		txs       int
		opsPerTx  int
		opCode    string
		txRes     string
		innerCode *string
		allOps    bool
		expectOK  bool
	}{
		{"1_small_valid_1tx_1op", 1, 1, shortOp, "txSUCCESS", nil, false, true},
		{"2_typical_valid_10tx_2op", 10, 2, shortOp, "txSUCCESS", nil, false, true},
		{"3_max_tx_count_32tx_1op", 32, 1, shortOp, "txSUCCESS", nil, false, true},
		{"4_max_total_ops_20tx_10op_200", 20, 10, shortOp, "txSUCCESS", nil, false, true},
		{"5_longest_enum_20tx_10op_long", 20, 10, longOp, "txFEE_BUMP_INNER_FAILED", &innerLong, false, true},
		{"6_all_27_op_types_32tx_6op_192", 32, 6, longOp, "txFEE_BUMP_INNER_FAILED", &innerLong, true, true},
	}

	for _, sc := range projCases {
		p := buildFullOpProjection(sc.txs, sc.opsPerTx, sc.opCode, sc.txRes, sc.innerCode, sc.allOps, 0)
		raw, err := adapter.CanonicalOperationProjectionJSON(p)
		if (err == nil) != sc.expectOK {
			t.Fatalf("%s: expected ok=%v, got err=%v", sc.name, sc.expectOK, err)
		}
		if err := adapter.ValidateOperationSemanticProjection(p); (err == nil) != sc.expectOK {
			t.Fatalf("%s: ValidateOperationSemanticProjection mismatch: %v", sc.name, err)
		}
		t.Logf("PROJECTION %-32s txs=%2d ops=%3d bytes=%5d (<=24KiB? %v)",
			sc.name, sc.txs, sc.txs*sc.opsPerTx, len(raw), len(raw) <= adapter.MaxOperationProjectionBytes)
	}

	// 7-9: Production-faithful ComparisonReportV2 measurements + schema validation
	adapter3 := []string{"go-ingest", "js-xdr", "rust-xdr"}
	adapter8 := []string{"a1", "a2", "a3", "a4", "a5", "a6", "a7", "a8"}

	// Distinct canonical codes for realistic worst-case 8-way mismatch
	distinctOpCodes := []string{
		"opINNER:BEGIN_SPONSORING_FUTURE_RESERVES_RESULT:-1",
		"opINNER:PATH_PAYMENT_STRICT_RECEIVE_RESULT:-2",
		"opINNER:CREATE_PASSIVE_SELL_OFFER_RESULT:-3",
		"opINNER:CLAWBACK_CLAIMABLE_BALANCE_RESULT:-4",
		"opINNER:LIQUIDITY_POOL_WITHDRAW_RESULT:-5",
		"opINNER:INVOKE_HOST_FUNCTION_RESULT:-6",
		"opINNER:EXTEND_FOOTPRINT_TTL_RESULT:-7",
		"opINNER:RESTORE_FOOTPRINT_RESULT:-8",
	}
	distinctTxRes := []string{
		"txFEE_BUMP_INNER_FAILED", "txFEE_BUMP_INNER_SUCCESS", "txFEE_BUMP_INNER_FAILED", "txFEE_BUMP_INNER_SUCCESS",
		"txFEE_BUMP_INNER_FAILED", "txFEE_BUMP_INNER_SUCCESS", "txFEE_BUMP_INNER_FAILED", "txFEE_BUMP_INNER_SUCCESS",
	}
	distinctInner := []string{
		"txBAD_MIN_SEQ_AGE_OR_GAP", "txINSUFFICIENT_BALANCE", "txINSUFFICIENT_FEE", "txBAD_SPONSORSHIP",
		"txFROZEN_KEY_ACCESSED", "txSOROBAN_INVALID", "txMISSING_OPERATION", "txINTERNAL_ERROR",
	}

	for _, cfg := range []struct {
		name     string
		txs      int
		opsPerTx int
		adapters []string
		mismatch bool
	}{
		{"7_3way_match_max_32tx_192ops", 32, 6, adapter3, false},
		{"8_8way_match_max_32tx_192ops", 32, 6, adapter8, false},
		{"9_8way_mismatch_max_32tx_192ops", 32, 6, adapter8, true},
		{"10_8way_mismatch_20tx_200ops", 20, 10, adapter8, true},
	} {
		projs := make([]*adapter.OperationSemanticProjection, len(cfg.adapters))
		for idx := range cfg.adapters {
			vIdx := 0
			opCode := longOp
			txRes := "txFEE_BUMP_INNER_FAILED"
			inCode := innerLong
			if cfg.mismatch {
				vIdx = idx
				opCode = distinctOpCodes[idx]
				txRes = distinctTxRes[idx]
				inCode = distinctInner[idx]
			}
			projs[idx] = buildFullOpProjection(cfg.txs, cfg.opsPerTx, opCode, txRes, &inCode, true, vIdx)
		}
		projRaw, err := adapter.CanonicalOperationProjectionJSON(projs[0])
		if err != nil {
			t.Fatalf("%s: CanonicalOperationProjectionJSON: %v", cfg.name, err)
		}
		repRaw, fc, dc, valErr := buildFaithfulOpsComparisonReportV2(projs, cfg.adapters)
		t.Logf("REPORT     %-32s projB=%5d adapters=%d txs=%2d ops=%3d fields=%3d diffs=%3d reportB=%7d schemaValid=%v (<=1MiB? %v)",
			cfg.name, len(projRaw), len(cfg.adapters), cfg.txs, cfg.txs*cfg.opsPerTx, fc, dc, len(repRaw), valErr == nil, int64(len(repRaw)) <= evidence.MaxManifestBytes)
		if valErr != nil {
			t.Fatalf("%s: report validation failed (reportB=%d): %v", cfg.name, len(repRaw), valErr)
		}
	}
}
