package main

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/stellar/go-stellar-sdk/xdr"
)

func TestInspectBytesMinimalV0(t *testing.T) {
	lcm := xdr.LedgerCloseMeta{
		V: 0,
		V0: &xdr.LedgerCloseMetaV0{
			LedgerHeader: xdr.LedgerHeaderHistoryEntry{
				Header: xdr.LedgerHeader{
					LedgerSeq:     42,
					LedgerVersion: 12,
				},
			},
		},
	}
	var buf bytes.Buffer
	if _, err := xdr.Marshal(&buf, lcm); err != nil {
		t.Fatalf("marshal: %v", err)
	}
	rep, err := inspectBytes(buf.Bytes())
	if err != nil {
		t.Fatalf("inspectBytes: %v", err)
	}
	if rep.LedgerSequence != 42 || rep.ProtocolVersion != 12 || rep.LedgerCloseMetaV != 0 {
		t.Fatalf("unexpected report header: %+v", rep)
	}
	if rep.TxSetType != "TransactionSetV0" {
		t.Fatalf("unexpected tx_set_type: %q", rep.TxSetType)
	}
}

func TestRunRejectsMissingInput(t *testing.T) {
	var out bytes.Buffer
	if err := run(nil, &out); err == nil {
		t.Fatal("expected error when --input is omitted")
	}
	if err := run([]string{"--input", filepath.Join(t.TempDir(), "missing.xdr")}, &out); err == nil {
		t.Fatal("expected error for missing input file")
	}
}
