package adapter

import (
	"errors"
	"strings"
	"testing"
)

func validSharedProjection() *LedgerSemanticProjection {
	h1 := strings.Repeat("1", 64)
	h2 := strings.Repeat("2", 64)
	tx1 := strings.Repeat("a", 64)
	return &LedgerSemanticProjection{
		ProjectionVersion: ProjectionVersion,
		XDRType:           InputFormatLedgerCloseMeta,
		OuterVariant:      1,
		Ledger: LedgerProjection{
			Sequence:           4242,
			ProtocolVersion:    21,
			CloseTimeUnix:      1700000100,
			LedgerHash:         h1,
			PreviousLedgerHash: h2,
		},
		Transactions: TransactionsProjection{
			Total:           1,
			Successful:      1,
			Failed:          0,
			Hashes:          []string{tx1},
			HashesTruncated: false,
		},
	}
}

func TestParseLedgerSemanticProjection_ValidAndCanonicalHash(t *testing.T) {
	p := validSharedProjection()
	raw, err := CanonicalProjectionJSON(p)
	if err != nil {
		t.Fatalf("CanonicalProjectionJSON: %v", err)
	}

	parsed, err := ParseLedgerSemanticProjection(raw)
	if err != nil {
		t.Fatalf("ParseLedgerSemanticProjection: %v", err)
	}
	if parsed.Ledger.Sequence != 4242 || parsed.Transactions.Total != 1 {
		t.Fatalf("unexpected parsed projection: %+v", parsed)
	}

	hash1, err := CanonicalProjectionHash(p)
	if err != nil {
		t.Fatalf("CanonicalProjectionHash: %v", err)
	}
	hash2, err := CanonicalProjectionHash(parsed)
	if err != nil {
		t.Fatalf("CanonicalProjectionHash(parsed): %v", err)
	}
	if hash1 != hash2 {
		t.Fatalf("hash mismatch: %s vs %s", hash1, hash2)
	}

	// Changing any field changes the canonical hash.
	p2 := validSharedProjection()
	p2.Ledger.Sequence = 4243
	hash3, err := CanonicalProjectionHash(p2)
	if err != nil {
		t.Fatal(err)
	}
	if hash1 == hash3 {
		t.Fatal("expected different canonical hash when sequence changes")
	}
}

func TestParseLedgerSemanticProjection_RejectsInvalidInputs(t *testing.T) {
	h1 := strings.Repeat("1", 64)
	h2 := strings.Repeat("2", 64)

	cases := []struct {
		name string
		raw  string
	}{
		{"empty", ""},
		{"null", "null"},
		{"array", "[]"},
		{"unknown_field", `{"projection_version":"1","xdr_type":"LedgerCloseMeta","outer_variant":1,"extra":true,"ledger":{"sequence":1,"protocol_version":21,"close_time_unix":1,"ledger_hash":"` + h1 + `","previous_ledger_hash":"` + h2 + `"},"transactions":{"total":0,"successful":0,"failed":0,"hashes":[],"hashes_truncated":false}}`},
		{"trailing_json", `{"projection_version":"1","xdr_type":"LedgerCloseMeta","outer_variant":1,"ledger":{"sequence":1,"protocol_version":21,"close_time_unix":1,"ledger_hash":"` + h1 + `","previous_ledger_hash":"` + h2 + `"},"transactions":{"total":0,"successful":0,"failed":0,"hashes":[],"hashes_truncated":false}}{}`},
		{"missing_sequence", `{"projection_version":"1","xdr_type":"LedgerCloseMeta","outer_variant":1,"ledger":{"protocol_version":21,"close_time_unix":1,"ledger_hash":"` + h1 + `","previous_ledger_hash":"` + h2 + `"},"transactions":{"total":0,"successful":0,"failed":0,"hashes":[],"hashes_truncated":false}}`},
		{"wrong_projection_version", `{"projection_version":"2","xdr_type":"LedgerCloseMeta","outer_variant":1,"ledger":{"sequence":1,"protocol_version":21,"close_time_unix":1,"ledger_hash":"` + h1 + `","previous_ledger_hash":"` + h2 + `"},"transactions":{"total":0,"successful":0,"failed":0,"hashes":[],"hashes_truncated":false}}`},
		{"wrong_outer_variant", `{"projection_version":"1","xdr_type":"LedgerCloseMeta","outer_variant":9,"ledger":{"sequence":1,"protocol_version":21,"close_time_unix":1,"ledger_hash":"` + h1 + `","previous_ledger_hash":"` + h2 + `"},"transactions":{"total":0,"successful":0,"failed":0,"hashes":[],"hashes_truncated":false}}`},
		{"bad_ledger_hash", `{"projection_version":"1","xdr_type":"LedgerCloseMeta","outer_variant":1,"ledger":{"sequence":1,"protocol_version":21,"close_time_unix":1,"ledger_hash":"BAD","previous_ledger_hash":"` + h2 + `"},"transactions":{"total":0,"successful":0,"failed":0,"hashes":[],"hashes_truncated":false}}`},
		{"inconsistent_tx_counts", `{"projection_version":"1","xdr_type":"LedgerCloseMeta","outer_variant":1,"ledger":{"sequence":1,"protocol_version":21,"close_time_unix":1,"ledger_hash":"` + h1 + `","previous_ledger_hash":"` + h2 + `"},"transactions":{"total":2,"successful":1,"failed":0,"hashes":[],"hashes_truncated":false}}`},
		{"inconsistent_truncation", `{"projection_version":"1","xdr_type":"LedgerCloseMeta","outer_variant":1,"ledger":{"sequence":1,"protocol_version":21,"close_time_unix":1,"ledger_hash":"` + h1 + `","previous_ledger_hash":"` + h2 + `"},"transactions":{"total":0,"successful":0,"failed":0,"hashes":[],"hashes_truncated":true}}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseLedgerSemanticProjection([]byte(tc.raw))
			if !errors.Is(err, ErrInvalidResult) {
				t.Fatalf("got err=%v, want ErrInvalidResult", err)
			}
		})
	}
}
