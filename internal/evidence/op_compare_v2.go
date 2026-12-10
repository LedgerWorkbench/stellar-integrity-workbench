package evidence

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/adapter"
)

// AdapterOperationProjectionInput pairs an allowlisted adapter ID with its decoded ops-1 projection.
type AdapterOperationProjectionInput struct {
	AdapterID  string
	Projection *adapter.OperationSemanticProjection
}

// CompareOperationProjectionsMulti performs a deterministic, adapter-neutral
// field-by-field comparison across 2 to 8 OperationSemanticProjection ("ops-1")
// results without sorting tx_processing or op_result_codes or coercing types.
func CompareOperationProjectionsMulti(inputs []AdapterOperationProjectionInput) (string, []MultiFieldComparison, []MultiDiscrepancy, error) {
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

	compareField := func(path string, extract func(*adapter.OperationSemanticProjection) any) {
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

	compareField("$.projection_version", func(p *adapter.OperationSemanticProjection) any { return p.ProjectionVersion })
	compareField("$.xdr_type", func(p *adapter.OperationSemanticProjection) any { return p.XDRType })
	compareField("$.outer_variant", func(p *adapter.OperationSemanticProjection) any { return p.OuterVariant })

	compareField("$.ledger.sequence", func(p *adapter.OperationSemanticProjection) any { return p.Ledger.Sequence })
	compareField("$.ledger.protocol_version", func(p *adapter.OperationSemanticProjection) any { return p.Ledger.ProtocolVersion })
	compareField("$.ledger.close_time_unix", func(p *adapter.OperationSemanticProjection) any { return p.Ledger.CloseTimeUnix })
	compareField("$.ledger.ledger_hash", func(p *adapter.OperationSemanticProjection) any { return p.Ledger.LedgerHash })
	compareField("$.ledger.previous_ledger_hash", func(p *adapter.OperationSemanticProjection) any { return p.Ledger.PreviousLedgerHash })

	compareField("$.tx_set_summary.envelope_count", func(p *adapter.OperationSemanticProjection) any { return p.TxSetSummary.EnvelopeCount })
	compareField("$.tx_set_summary.envelope_type_counts.tx_v0", func(p *adapter.OperationSemanticProjection) any { return p.TxSetSummary.EnvelopeTypeCounts.TxV0 })
	compareField("$.tx_set_summary.envelope_type_counts.tx", func(p *adapter.OperationSemanticProjection) any { return p.TxSetSummary.EnvelopeTypeCounts.Tx })
	compareField("$.tx_set_summary.envelope_type_counts.fee_bump", func(p *adapter.OperationSemanticProjection) any { return p.TxSetSummary.EnvelopeTypeCounts.FeeBump })
	compareField("$.tx_set_summary.muxed_source_count", func(p *adapter.OperationSemanticProjection) any { return p.TxSetSummary.MuxedSourceCount })

	opKeySet := make(map[string]struct{})
	for _, in := range inputs {
		for k := range in.Projection.TxSetSummary.OpTypeCounts {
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
		compareField(fmt.Sprintf("$.tx_set_summary.op_type_counts.%s", opKey), func(p *adapter.OperationSemanticProjection) any {
			if v, ok := p.TxSetSummary.OpTypeCounts[opKey]; ok {
				return v
			}
			return nil
		})
	}

	maxTxs := 0
	for _, in := range inputs {
		if len(in.Projection.TxProcessing) > maxTxs {
			maxTxs = len(in.Projection.TxProcessing)
		}
	}
	for i := 0; i < maxTxs; i++ {
		idx := i
		compareField(fmt.Sprintf("$.tx_processing[%d].tx_hash", idx), func(p *adapter.OperationSemanticProjection) any {
			if idx < len(p.TxProcessing) {
				return p.TxProcessing[idx].TxHash
			}
			return nil
		})
		compareField(fmt.Sprintf("$.tx_processing[%d].tx_result_code", idx), func(p *adapter.OperationSemanticProjection) any {
			if idx < len(p.TxProcessing) {
				return p.TxProcessing[idx].TxResultCode
			}
			return nil
		})
		compareField(fmt.Sprintf("$.tx_processing[%d].has_inner_result", idx), func(p *adapter.OperationSemanticProjection) any {
			if idx < len(p.TxProcessing) {
				return p.TxProcessing[idx].HasInnerResult
			}
			return nil
		})
		compareField(fmt.Sprintf("$.tx_processing[%d].inner_tx_result_code", idx), func(p *adapter.OperationSemanticProjection) any {
			if idx < len(p.TxProcessing) {
				if p.TxProcessing[idx].InnerTxResultCode == nil {
					return nil
				}
				return *p.TxProcessing[idx].InnerTxResultCode
			}
			return nil
		})
		compareField(fmt.Sprintf("$.tx_processing[%d].tx_meta_version", idx), func(p *adapter.OperationSemanticProjection) any {
			if idx < len(p.TxProcessing) {
				return p.TxProcessing[idx].TxMetaVersion
			}
			return nil
		})
		compareField(fmt.Sprintf("$.tx_processing[%d].op_meta_count", idx), func(p *adapter.OperationSemanticProjection) any {
			if idx < len(p.TxProcessing) {
				return p.TxProcessing[idx].OpMetaCount
			}
			return nil
		})

		maxOps := 0
		for _, in := range inputs {
			if idx < len(in.Projection.TxProcessing) && len(in.Projection.TxProcessing[idx].OpResultCodes) > maxOps {
				maxOps = len(in.Projection.TxProcessing[idx].OpResultCodes)
			}
		}
		for j := 0; j < maxOps; j++ {
			opIdx := j
			compareField(fmt.Sprintf("$.tx_processing[%d].op_result_codes[%d]", idx, opIdx), func(p *adapter.OperationSemanticProjection) any {
				if idx < len(p.TxProcessing) && opIdx < len(p.TxProcessing[idx].OpResultCodes) {
					return p.TxProcessing[idx].OpResultCodes[opIdx]
				}
				return nil
			})
		}
	}

	if diffs == nil {
		diffs = []MultiDiscrepancy{}
	}
	if len(diffs) > 0 {
		return ComparisonStatusMismatch, fields, diffs, nil
	}
	return ComparisonStatusMatch, fields, diffs, nil
}
