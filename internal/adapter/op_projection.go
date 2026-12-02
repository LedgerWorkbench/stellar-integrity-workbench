package adapter

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
)

const (
	// OperationProjectionVersion is the schema version of OperationSemanticProjection.
	OperationProjectionVersion = "ops-1"

	// MaxProjectedOperationTxs bounds the number of tx_processing entries in ops-1.
	// Empirically lowered from 256 to 32 in Phase 9 Unit 2 so worst-case 8-way
	// mismatch ComparisonReportV2 outputs remain within evidence.MaxManifestBytes (1 MiB).
	MaxProjectedOperationTxs = 32

	// MaxProjectedOperationsTotal bounds total op_result_codes entries across all
	// tx_processing entries in ops-1. Empirically calibrated to 200 so that even
	// with all 27 op_type_counts, 32 txs, and 8-way worst-case disagreements,
	// ComparisonReportV2 remains under evidence.MaxManifestBytes (1 MiB).
	MaxProjectedOperationsTotal = 200

	// MaxOperationProjectionBytes is the per-projection byte ceiling (24 KiB),
	// empirically calibrated in Phase 9 Unit 2 alongside MaxProjectedOperationTxs
	// and MaxProjectedOperationsTotal.
	MaxOperationProjectionBytes = 24576

	// MaxOperationsPerTx is the Stellar protocol maximum operations per transaction.
	MaxOperationsPerTx = 100
)

var opInnerPattern = regexp.MustCompile(`^opINNER:([A-Z0-9_]+):-?[0-9]+$`)

// OperationSemanticProjection is the implementation-neutral, deterministic
// operation-level summary projection ("ops-1") extracted from LedgerCloseMeta
// without network_passphrase.
type OperationSemanticProjection struct {
	ProjectionVersion string                       `json:"projection_version"`
	XDRType           string                       `json:"xdr_type"`
	OuterVariant      int32                        `json:"outer_variant"`
	Ledger            LedgerProjection             `json:"ledger"`
	TxSetSummary      TxSetSummaryProjection       `json:"tx_set_summary"`
	TxProcessing      []OperationTxProcessingEntry `json:"tx_processing"`
}

// TxSetSummaryProjection holds passphrase-free envelope and operation-type summaries.
type TxSetSummaryProjection struct {
	EnvelopeCount      uint32             `json:"envelope_count"`
	EnvelopeTypeCounts EnvelopeTypeCounts `json:"envelope_type_counts"`
	OpTypeCounts       map[string]uint32  `json:"op_type_counts"`
	MuxedSourceCount   uint32             `json:"muxed_source_count"`
}

// EnvelopeTypeCounts counts TransactionEnvelope variants across tx_set.
type EnvelopeTypeCounts struct {
	TxV0    uint32 `json:"tx_v0"`
	Tx      uint32 `json:"tx"`
	FeeBump uint32 `json:"fee_bump"`
}

// OperationTxProcessingEntry records facts directly observable from TransactionResultMeta
// in tx_processing application order.
type OperationTxProcessingEntry struct {
	TxHash            string   `json:"tx_hash"`
	TxResultCode      string   `json:"tx_result_code"`
	HasInnerResult    bool     `json:"has_inner_result"`
	InnerTxResultCode *string  `json:"inner_tx_result_code"`
	TxMetaVersion     int32    `json:"tx_meta_version"`
	OpMetaCount       uint32   `json:"op_meta_count"`
	OpResultCodes     []string `json:"op_result_codes"`
}

// ParseOperationSemanticProjection strictly decodes and validates a JSON-encoded
// OperationSemanticProjection ("ops-1").
func ParseOperationSemanticProjection(raw []byte) (*OperationSemanticProjection, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("%w: operation semantic_projection is empty", ErrInvalidResult)
	}
	if len(raw) > MaxOperationProjectionBytes {
		return nil, fmt.Errorf("%w: operation semantic_projection size %d exceeds MaxOperationProjectionBytes (%d)",
			ErrInvalidResult, len(raw), MaxOperationProjectionBytes)
	}

	var proj OperationSemanticProjection
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&proj); err != nil {
		return nil, fmt.Errorf("%w: decode operation semantic_projection: %v", ErrInvalidResult, err)
	}
	if err := ensureDecoderEOF(dec, ErrInvalidResult); err != nil {
		return nil, err
	}

	if err := validateOperationProjectionStructure(&proj); err != nil {
		return nil, err
	}
	return &proj, nil
}

// ValidateOperationSemanticProjection validates all semantic invariants of ops-1,
// including fee-bump InnerResultPair rules, canonical enums, and resource ceilings
// (including the canonical serialized byte limit MaxOperationProjectionBytes).
func ValidateOperationSemanticProjection(p *OperationSemanticProjection) error {
	if err := validateOperationProjectionStructure(p); err != nil {
		return err
	}
	b, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("%w: marshal operation semantic_projection: %v", ErrInvalidResult, err)
	}
	if len(b) > MaxOperationProjectionBytes {
		return fmt.Errorf("%w: canonical operation semantic_projection size %d exceeds MaxOperationProjectionBytes (%d)",
			ErrInvalidResult, len(b), MaxOperationProjectionBytes)
	}
	return nil
}

func validateOperationProjectionStructure(p *OperationSemanticProjection) error {
	if p == nil {
		return fmt.Errorf("%w: operation semantic_projection is nil", ErrInvalidResult)
	}
	if p.ProjectionVersion != OperationProjectionVersion {
		return fmt.Errorf("%w: unsupported projection_version %q (expected %q)",
			ErrInvalidResult, p.ProjectionVersion, OperationProjectionVersion)
	}
	if p.XDRType != InputFormatLedgerCloseMeta {
		return fmt.Errorf("%w: unsupported xdr_type %q (expected %q)",
			ErrInvalidResult, p.XDRType, InputFormatLedgerCloseMeta)
	}
	if p.OuterVariant < 0 || p.OuterVariant > 2 {
		return fmt.Errorf("%w: invalid outer_variant %d (expected 0, 1, or 2)", ErrInvalidResult, p.OuterVariant)
	}
	if p.Ledger.Sequence == 0 {
		return fmt.Errorf("%w: ledger.sequence must be positive", ErrInvalidResult)
	}
	if !sha256Pattern.MatchString(p.Ledger.LedgerHash) {
		return fmt.Errorf("%w: ledger.ledger_hash must be 64 lowercase hex chars", ErrInvalidResult)
	}
	if !sha256Pattern.MatchString(p.Ledger.PreviousLedgerHash) {
		return fmt.Errorf("%w: ledger.previous_ledger_hash must be 64 lowercase hex chars", ErrInvalidResult)
	}
	if p.TxSetSummary.OpTypeCounts == nil {
		return fmt.Errorf("%w: tx_set_summary.op_type_counts must not be nil", ErrInvalidResult)
	}
	envSum := p.TxSetSummary.EnvelopeTypeCounts.TxV0 +
		p.TxSetSummary.EnvelopeTypeCounts.Tx +
		p.TxSetSummary.EnvelopeTypeCounts.FeeBump
	if envSum != p.TxSetSummary.EnvelopeCount {
		return fmt.Errorf("%w: tx_set_summary.envelope_count (%d) != sum of envelope_type_counts (%d)",
			ErrInvalidResult, p.TxSetSummary.EnvelopeCount, envSum)
	}
	for opName := range p.TxSetSummary.OpTypeCounts {
		if _, ok := validCanonicalOpTypes[opName]; !ok {
			return fmt.Errorf("%w: unknown canonical operation type %q in op_type_counts", ErrInvalidResult, opName)
		}
	}
	if p.TxProcessing == nil {
		return fmt.Errorf("%w: tx_processing must not be nil", ErrInvalidResult)
	}
	if len(p.TxProcessing) > MaxProjectedOperationTxs {
		return fmt.Errorf("%w: tx_processing length %d exceeds MaxProjectedOperationTxs (%d)",
			ErrInvalidResult, len(p.TxProcessing), MaxProjectedOperationTxs)
	}

	totalOps := 0
	for i, entry := range p.TxProcessing {
		if err := validateOpTxProcessingEntry(i, entry); err != nil {
			return err
		}
		totalOps += len(entry.OpResultCodes)
	}
	if totalOps > MaxProjectedOperationsTotal {
		return fmt.Errorf("%w: total op_result_codes count %d exceeds MaxProjectedOperationsTotal (%d)",
			ErrInvalidResult, totalOps, MaxProjectedOperationsTotal)
	}
	return nil
}

func validateOpTxProcessingEntry(idx int, e OperationTxProcessingEntry) error {
	if !sha256Pattern.MatchString(e.TxHash) {
		return fmt.Errorf("%w: tx_processing[%d].tx_hash must be 64 lowercase hex chars", ErrInvalidResult, idx)
	}
	if _, ok := validCanonicalTxResultCodes[e.TxResultCode]; !ok {
		return fmt.Errorf("%w: tx_processing[%d].tx_result_code %q is not a canonical TransactionResultCode",
			ErrInvalidResult, idx, e.TxResultCode)
	}

	isFeeBumpInner := e.TxResultCode == "txFEE_BUMP_INNER_SUCCESS" || e.TxResultCode == "txFEE_BUMP_INNER_FAILED"
	if e.HasInnerResult != isFeeBumpInner {
		return fmt.Errorf("%w: tx_processing[%d].has_inner_result=%v inconsistent with tx_result_code %q",
			ErrInvalidResult, idx, e.HasInnerResult, e.TxResultCode)
	}
	if e.HasInnerResult {
		if e.InnerTxResultCode == nil || strings.TrimSpace(*e.InnerTxResultCode) == "" {
			return fmt.Errorf("%w: tx_processing[%d].inner_tx_result_code must be non-null when has_inner_result=true",
				ErrInvalidResult, idx)
		}
		if _, ok := validCanonicalTxResultCodes[*e.InnerTxResultCode]; !ok {
			return fmt.Errorf("%w: tx_processing[%d].inner_tx_result_code %q is not a canonical TransactionResultCode",
				ErrInvalidResult, idx, *e.InnerTxResultCode)
		}
	} else if e.InnerTxResultCode != nil {
		return fmt.Errorf("%w: tx_processing[%d].inner_tx_result_code must be null when has_inner_result=false",
			ErrInvalidResult, idx)
	}

	if e.TxMetaVersion < 0 || e.TxMetaVersion > 4 {
		return fmt.Errorf("%w: tx_processing[%d].tx_meta_version %d out of range 0..4",
			ErrInvalidResult, idx, e.TxMetaVersion)
	}
	if e.OpResultCodes == nil {
		return fmt.Errorf("%w: tx_processing[%d].op_result_codes must not be nil", ErrInvalidResult, idx)
	}
	if len(e.OpResultCodes) > MaxOperationsPerTx {
		return fmt.Errorf("%w: tx_processing[%d].op_result_codes length %d exceeds %d",
			ErrInvalidResult, idx, len(e.OpResultCodes), MaxOperationsPerTx)
	}
	for j, code := range e.OpResultCodes {
		if !isValidOpResultEntry(code) {
			return fmt.Errorf("%w: tx_processing[%d].op_result_codes[%d] %q is not a valid canonical operation result",
				ErrInvalidResult, idx, j, code)
		}
	}
	return nil
}

func isValidOpResultEntry(s string) bool {
	if _, ok := validCanonicalOpResultCodes[s]; ok && s != "opINNER" {
		return true
	}
	m := opInnerPattern.FindStringSubmatch(s)
	if m == nil {
		return false
	}
	_, ok := validCanonicalOpResultTrArms[m[1]]
	return ok
}

// CanonicalOperationProjectionJSON validates and serializes OperationSemanticProjection
// as deterministic compact JSON with sorted map keys, enforcing MaxOperationProjectionBytes
// in a single serialization pass without silent truncation.
func CanonicalOperationProjectionJSON(p *OperationSemanticProjection) ([]byte, error) {
	if err := validateOperationProjectionStructure(p); err != nil {
		return nil, err
	}
	b, err := json.Marshal(p)
	if err != nil {
		return nil, fmt.Errorf("%w: marshal operation semantic_projection: %v", ErrInvalidResult, err)
	}
	if len(b) > MaxOperationProjectionBytes {
		return nil, fmt.Errorf("%w: canonical operation semantic_projection size %d exceeds MaxOperationProjectionBytes (%d)",
			ErrInvalidResult, len(b), MaxOperationProjectionBytes)
	}
	return b, nil
}

// CanonicalOperationProjectionHash returns the SHA-256 hex digest of
// CanonicalOperationProjectionJSON.
func CanonicalOperationProjectionHash(p *OperationSemanticProjection) (string, error) {
	b, err := CanonicalOperationProjectionJSON(p)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}
