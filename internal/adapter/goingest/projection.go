package goingest

import (
	"fmt"

	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/adapter"
	ingestledger "github.com/stellar/go-stellar-sdk/ingest/ledger"
)

const (
	// ProjectionVersion is the schema version of the go-ingest semantic projection.
	ProjectionVersion = adapter.ProjectionVersion

	// MaxProjectedTxHashes bounds the number of transaction hashes included in
	// SemanticProjection.Transactions.Hashes to keep semantic outputs bounded.
	MaxProjectedTxHashes = adapter.MaxProjectedTxHashes
)

// SemanticProjection aliases the shared implementation-neutral projection contract.
type SemanticProjection = adapter.LedgerSemanticProjection

// LedgerProjection aliases the shared ledger projection contract.
type LedgerProjection = adapter.LedgerProjection

// TransactionsProjection aliases the shared transactions projection contract.
type TransactionsProjection = adapter.TransactionsProjection

// BuildSemanticProjection constructs a deterministic SemanticProjection from
// a validated DecodedLedgerMeta using MaxProjectedTxHashes as the hash bound.
func BuildSemanticProjection(decoded *DecodedLedgerMeta) (*SemanticProjection, error) {
	return BuildSemanticProjectionWithLimit(decoded, MaxProjectedTxHashes)
}

// BuildSemanticProjectionWithLimit constructs a deterministic SemanticProjection
// with an explicit upper bound on projected transaction hashes.
func BuildSemanticProjectionWithLimit(decoded *DecodedLedgerMeta, maxHashes int) (proj *SemanticProjection, err error) {
	if decoded == nil {
		return nil, newError(ErrProjectionFailed, "projection", "nil_decoded_meta",
			"decoded LedgerCloseMeta must not be nil", nil)
	}
	if maxHashes < 0 {
		return nil, newError(ErrProjectionFailed, "projection", "invalid_hash_limit",
			fmt.Sprintf("maxHashes must be non-negative, got %d", maxHashes), nil)
	}

	// Defensive boundary: convert any unexpected SDK panic into a structured error.
	defer func() {
		if r := recover(); r != nil {
			proj = nil
			err = newError(ErrProjectionFailed, "projection", "sdk_panic_recovered",
				fmt.Sprintf("unexpected panic while projecting LedgerCloseMeta: %v", r), nil)
		}
	}()

	if err := validateLedgerCloseMetaStructure(&decoded.Meta); err != nil {
		return nil, err
	}

	successCount, totalCount := ingestledger.TransactionCounts(decoded.Meta)
	processingCount := decoded.Meta.CountTransactions()
	if int(totalCount) != processingCount {
		return nil, newError(ErrProjectionFailed, "projection", "tx_count_inconsistent",
			fmt.Sprintf("TransactionCounts reported %d transactions but CountTransactions reported %d",
				totalCount, processingCount), nil)
	}
	if successCount > totalCount {
		return nil, newError(ErrProjectionFailed, "projection", "tx_success_exceeds_total",
			fmt.Sprintf("successful transaction count %d exceeds total %d", successCount, totalCount), nil)
	}

	failedCount := totalCount - successCount

	limit := processingCount
	truncated := false
	if limit > maxHashes {
		limit = maxHashes
		truncated = true
	}

	hashes := make([]string, 0, limit)
	for i := 0; i < limit; i++ {
		hashes = append(hashes, decoded.Meta.TransactionHash(i).HexString())
	}

	return &SemanticProjection{
		ProjectionVersion: ProjectionVersion,
		XDRType:           "LedgerCloseMeta",
		OuterVariant:      decoded.OuterVariant,
		Ledger: LedgerProjection{
			Sequence:           decoded.Meta.LedgerSequence(),
			ProtocolVersion:    decoded.Meta.ProtocolVersion(),
			CloseTimeUnix:      decoded.Meta.LedgerCloseTime(),
			LedgerHash:         decoded.Meta.LedgerHash().HexString(),
			PreviousLedgerHash: decoded.Meta.PreviousLedgerHash().HexString(),
		},
		Transactions: TransactionsProjection{
			Total:           totalCount,
			Successful:      successCount,
			Failed:          failedCount,
			Hashes:          hashes,
			HashesTruncated: truncated,
		},
	}, nil
}
