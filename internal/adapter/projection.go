package adapter

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
)

const (
	// ProjectionVersion is the schema version of the shared ledger semantic projection.
	ProjectionVersion = "1"

	// MaxProjectedTxHashes bounds the number of transaction hashes included in
	// LedgerSemanticProjection.Transactions.Hashes to keep semantic outputs bounded.
	MaxProjectedTxHashes = 256
)

// LedgerSemanticProjection is the implementation-neutral, deterministic semantic
// summary extracted from a decoded LedgerCloseMeta XDR payload.
//
// Field order is part of the canonical serialization used by CanonicalProjectionHash.
type LedgerSemanticProjection struct {
	ProjectionVersion string                 `json:"projection_version"`
	XDRType           string                 `json:"xdr_type"`
	OuterVariant      int32                  `json:"outer_variant"`
	Ledger            LedgerProjection       `json:"ledger"`
	Transactions      TransactionsProjection `json:"transactions"`
}

// LedgerProjection holds verified ledger-header metadata.
type LedgerProjection struct {
	Sequence           uint32 `json:"sequence"`
	ProtocolVersion    uint32 `json:"protocol_version"`
	CloseTimeUnix      int64  `json:"close_time_unix"`
	LedgerHash         string `json:"ledger_hash"`
	PreviousLedgerHash string `json:"previous_ledger_hash"`
}

// TransactionsProjection holds verified transaction counts and bounded
// transaction hashes in processing order (matching TxProcessing[i]).
type TransactionsProjection struct {
	Total           uint32   `json:"total"`
	Successful      uint32   `json:"successful"`
	Failed          uint32   `json:"failed"`
	Hashes          []string `json:"hashes"`
	HashesTruncated bool     `json:"hashes_truncated"`
}

var (
	requiredProjectionTopKeys = []string{
		"projection_version",
		"xdr_type",
		"outer_variant",
		"ledger",
		"transactions",
	}
	requiredProjectionLedgerKeys = []string{
		"sequence",
		"protocol_version",
		"close_time_unix",
		"ledger_hash",
		"previous_ledger_hash",
	}
	requiredProjectionTxKeys = []string{
		"total",
		"successful",
		"failed",
		"hashes",
		"hashes_truncated",
	}
)

// ParseLedgerSemanticProjection strictly decodes and validates a JSON-encoded
// LedgerSemanticProjection. It rejects null, missing required fields, unknown
// fields, wrong JSON types, trailing JSON values, invalid hashes, inconsistent
// counts/truncation flags, and unsupported projection versions.
func ParseLedgerSemanticProjection(raw []byte) (*LedgerSemanticProjection, error) {
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil, fmt.Errorf("%w: semantic_projection is empty", ErrInvalidResult)
	}

	// First pass: verify input is a single non-null JSON object.
	var obj map[string]any
	objDec := json.NewDecoder(bytes.NewReader(raw))
	objDec.UseNumber()
	if err := objDec.Decode(&obj); err != nil {
		return nil, fmt.Errorf("%w: decode semantic_projection object: %v", ErrInvalidResult, err)
	}
	if obj == nil {
		return nil, fmt.Errorf("%w: semantic_projection must be a JSON object, got null", ErrInvalidResult)
	}
	if err := ensureDecoderEOF(objDec, ErrInvalidResult); err != nil {
		return nil, err
	}

	// Second pass: strict typed decode rejecting unknown fields and type mismatches.
	var proj LedgerSemanticProjection
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&proj); err != nil {
		return nil, fmt.Errorf("%w: decode semantic_projection: %v", ErrInvalidResult, err)
	}
	if err := ensureDecoderEOF(dec, ErrInvalidResult); err != nil {
		return nil, err
	}

	// Third pass: verify all required top-level and nested keys are present and non-null.
	if err := requireMapKeys(obj, "$", requiredProjectionTopKeys); err != nil {
		return nil, err
	}
	ledgerObj, ok := obj["ledger"].(map[string]any)
	if !ok || ledgerObj == nil {
		return nil, fmt.Errorf("%w: semantic_projection.ledger must be a JSON object", ErrInvalidResult)
	}
	if err := requireMapKeys(ledgerObj, "$.ledger", requiredProjectionLedgerKeys); err != nil {
		return nil, err
	}
	txObj, ok := obj["transactions"].(map[string]any)
	if !ok || txObj == nil {
		return nil, fmt.Errorf("%w: semantic_projection.transactions must be a JSON object", ErrInvalidResult)
	}
	if err := requireMapKeys(txObj, "$.transactions", requiredProjectionTxKeys); err != nil {
		return nil, err
	}
	if hashesSlice, ok := txObj["hashes"].([]any); !ok || hashesSlice == nil {
		return nil, fmt.Errorf("%w: semantic_projection.transactions.hashes must be a JSON array", ErrInvalidResult)
	}

	if err := ValidateLedgerSemanticProjection(&proj); err != nil {
		return nil, err
	}
	return &proj, nil
}

func requireMapKeys(m map[string]any, prefix string, keys []string) error {
	for _, k := range keys {
		val, exists := m[k]
		if !exists {
			return fmt.Errorf("%w: missing required field %s.%s", ErrInvalidResult, prefix, k)
		}
		if val == nil {
			return fmt.Errorf("%w: field %s.%s must not be null", ErrInvalidResult, prefix, k)
		}
	}
	return nil
}

// ValidateLedgerSemanticProjection validates all semantic invariants of a
// LedgerSemanticProjection independent of adapter self-reporting.
func ValidateLedgerSemanticProjection(p *LedgerSemanticProjection) error {
	if p == nil {
		return fmt.Errorf("%w: semantic_projection is nil", ErrInvalidResult)
	}
	if p.ProjectionVersion != ProjectionVersion {
		return fmt.Errorf("%w: unsupported projection_version %q (expected %q)",
			ErrInvalidResult, p.ProjectionVersion, ProjectionVersion)
	}
	if p.XDRType != InputFormatLedgerCloseMeta {
		return fmt.Errorf("%w: unsupported projection xdr_type %q (expected %q)",
			ErrInvalidResult, p.XDRType, InputFormatLedgerCloseMeta)
	}
	if p.OuterVariant < 0 || p.OuterVariant > 2 {
		return fmt.Errorf("%w: unsupported outer_variant %d (expected 0, 1, or 2)",
			ErrInvalidResult, p.OuterVariant)
	}
	if !sha256Pattern.MatchString(p.Ledger.LedgerHash) {
		return fmt.Errorf("%w: invalid ledger.ledger_hash %q", ErrInvalidResult, p.Ledger.LedgerHash)
	}
	if !sha256Pattern.MatchString(p.Ledger.PreviousLedgerHash) {
		return fmt.Errorf("%w: invalid ledger.previous_ledger_hash %q", ErrInvalidResult, p.Ledger.PreviousLedgerHash)
	}
	if uint64(p.Transactions.Successful)+uint64(p.Transactions.Failed) != uint64(p.Transactions.Total) {
		return fmt.Errorf("%w: transactions.successful (%d) + transactions.failed (%d) != transactions.total (%d)",
			ErrInvalidResult, p.Transactions.Successful, p.Transactions.Failed, p.Transactions.Total)
	}
	if p.Transactions.Hashes == nil {
		return fmt.Errorf("%w: transactions.hashes must not be nil", ErrInvalidResult)
	}
	if len(p.Transactions.Hashes) > MaxProjectedTxHashes {
		return fmt.Errorf("%w: transactions.hashes length %d exceeds max %d",
			ErrInvalidResult, len(p.Transactions.Hashes), MaxProjectedTxHashes)
	}
	for i, h := range p.Transactions.Hashes {
		if !sha256Pattern.MatchString(h) {
			return fmt.Errorf("%w: transactions.hashes[%d] is not a 64-char lowercase hex hash",
				ErrInvalidResult, i)
		}
	}
	if p.Transactions.HashesTruncated {
		if uint64(len(p.Transactions.Hashes)) >= uint64(p.Transactions.Total) {
			return fmt.Errorf("%w: transactions.hashes_truncated is true but hash count %d >= total %d",
				ErrInvalidResult, len(p.Transactions.Hashes), p.Transactions.Total)
		}
	} else {
		if uint64(len(p.Transactions.Hashes)) != uint64(p.Transactions.Total) {
			return fmt.Errorf("%w: transactions.hashes_truncated is false but hash count %d != total %d",
				ErrInvalidResult, len(p.Transactions.Hashes), p.Transactions.Total)
		}
	}
	return nil
}

// CanonicalProjectionJSON returns the deterministic compact UTF-8 JSON bytes
// of a validated LedgerSemanticProjection.
//
// Canonical rules:
//   - Fixed field order matching LedgerSemanticProjection struct declarations
//   - Compact JSON with no insignificant whitespace
//   - Exact integer representation and non-null empty array ([]) for Hashes
//   - Lowercase 64-character hex strings for all hashes
func CanonicalProjectionJSON(p *LedgerSemanticProjection) ([]byte, error) {
	if err := ValidateLedgerSemanticProjection(p); err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(p); err != nil {
		return nil, fmt.Errorf("encode canonical projection: %w", err)
	}
	// Trim the trailing newline added by json.Encoder.Encode.
	out := bytes.TrimSuffix(buf.Bytes(), []byte("\n"))
	if len(out) == 0 {
		return nil, io.ErrUnexpectedEOF
	}
	return out, nil
}

// CanonicalProjectionHash returns the lowercase SHA-256 hex digest of
// CanonicalProjectionJSON(p).
func CanonicalProjectionHash(p *LedgerSemanticProjection) (string, error) {
	canonical, err := CanonicalProjectionJSON(p)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(canonical)
	return hex.EncodeToString(sum[:]), nil
}
