// Command inspect-ledger-features directly inspects a raw LedgerCloseMeta XDR
// file using github.com/stellar/go-stellar-sdk/xdr and prints a structured JSON
// report of observed outer/inner variants, envelope types, preconditions,
// muxed accounts, signer key types, operation types, fee-bump inner results,
// and TransactionMeta versions.
//
// Usage:
//
//	go run ./tools/inspect-ledger-features --input lcm_65695102.xdr
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/stellar/go-stellar-sdk/xdr"
)

const maxInspectInputBytes = 64 * 1024 * 1024 // 64 MiB safety bound

type FeatureReport struct {
	InputBytes         int            `json:"input_bytes"`
	InputSHA256        string         `json:"input_sha256"`
	LedgerSequence     uint32         `json:"ledger_sequence"`
	ProtocolVersion    uint32         `json:"protocol_version"`
	LedgerCloseMetaV   int32          `json:"ledger_close_meta_v"`
	TxSetType          string         `json:"tx_set_type"`
	TransactionPhases  map[string]int `json:"transaction_phases"`
	TxCount            int            `json:"tx_count"`
	TxProcessingCount  int            `json:"tx_processing_count"`
	EnvelopeTypes      map[string]int `json:"envelope_types"`
	MuxedAccounts      map[string]int `json:"muxed_accounts"`
	PreconditionTypes  map[string]int `json:"precondition_types"`
	SignerKeyTypes     map[string]int `json:"signer_key_types"`
	OperationTypes     map[string]int `json:"operation_types"`
	TxResultCodes      map[string]int `json:"tx_result_codes"`
	InnerResultCount   int            `json:"inner_result_count"`
	TransactionMetaVs  map[string]int `json:"transaction_meta_vs"`
}

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "inspect-ledger-features: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("inspect-ledger-features", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var inputPath string
	fs.StringVar(&inputPath, "input", "", "path to LedgerCloseMeta XDR file")
	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("parse flags: %w", err)
	}
	if fs.NArg() > 0 {
		return fmt.Errorf("unexpected positional arguments: %v", fs.Args())
	}
	if inputPath == "" {
		return errors.New("--input is required")
	}

	info, err := os.Lstat(inputPath)
	if err != nil {
		return fmt.Errorf("stat %q: %w", inputPath, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing symlink input %q", inputPath)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("input %q is not a regular file", inputPath)
	}
	if info.Size() > maxInspectInputBytes {
		return fmt.Errorf("input %q size %d exceeds %d bytes", inputPath, info.Size(), maxInspectInputBytes)
	}

	data, err := os.ReadFile(inputPath)
	if err != nil {
		return fmt.Errorf("read %q: %w", inputPath, err)
	}
	if len(data) > maxInspectInputBytes {
		return fmt.Errorf("input %q exceeds %d bytes", inputPath, maxInspectInputBytes)
	}

	report, err := inspectBytes(data)
	if err != nil {
		return err
	}

	enc, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal report: %w", err)
	}
	_, err = fmt.Fprintln(stdout, string(enc))
	return err
}

func inspectBytes(data []byte) (*FeatureReport, error) {
	var lcm xdr.LedgerCloseMeta
	if err := xdr.SafeUnmarshal(data, &lcm); err != nil {
		return nil, fmt.Errorf("xdr.SafeUnmarshal LedgerCloseMeta: %w", err)
	}

	sum := sha256.Sum256(data)
	r := &FeatureReport{
		InputBytes:        len(data),
		InputSHA256:       hex.EncodeToString(sum[:]),
		LedgerSequence:    lcm.LedgerSequence(),
		ProtocolVersion:   uint32(lcm.ProtocolVersion()),
		LedgerCloseMetaV:  lcm.V,
		TransactionPhases: map[string]int{},
		EnvelopeTypes:     map[string]int{},
		MuxedAccounts:     map[string]int{},
		PreconditionTypes: map[string]int{},
		SignerKeyTypes:    map[string]int{},
		OperationTypes:    map[string]int{},
		TxResultCodes:     map[string]int{},
		TransactionMetaVs: map[string]int{},
	}

	var envs []xdr.TransactionEnvelope
	switch lcm.V {
	case 0:
		r.TxSetType = "TransactionSetV0"
		envs = lcm.MustV0().TxSet.Txs
		for _, p := range lcm.MustV0().TxProcessing {
			inspectTxProcessing(r, p.Result, p.TxApplyProcessing)
		}
		r.TxProcessingCount = len(lcm.MustV0().TxProcessing)
	case 1:
		v1 := lcm.MustV1()
		envs = collectGeneralizedTxSet(r, v1.TxSet)
		for _, p := range v1.TxProcessing {
			inspectTxProcessing(r, p.Result, p.TxApplyProcessing)
		}
		r.TxProcessingCount = len(v1.TxProcessing)
	case 2:
		v2 := lcm.MustV2()
		envs = collectGeneralizedTxSet(r, v2.TxSet)
		for _, p := range v2.TxProcessing {
			inspectTxProcessing(r, p.Result, p.TxApplyProcessing)
		}
		r.TxProcessingCount = len(v2.TxProcessing)
	default:
		return nil, fmt.Errorf("unsupported LedgerCloseMeta.V=%d", lcm.V)
	}

	r.TxCount = len(envs)
	for _, env := range envs {
		inspectEnvelope(r, env)
	}
	return r, nil
}

func collectGeneralizedTxSet(r *FeatureReport, ts xdr.GeneralizedTransactionSet) []xdr.TransactionEnvelope {
	r.TxSetType = fmt.Sprintf("GeneralizedTransactionSetV%d", ts.V)
	if ts.V != 1 || ts.V1TxSet == nil {
		return nil
	}
	var out []xdr.TransactionEnvelope
	for _, ph := range ts.V1TxSet.Phases {
		r.TransactionPhases[fmt.Sprintf("V%d", ph.V)]++
		switch ph.V {
		case 0:
			if ph.V0Components != nil {
				for _, c := range *ph.V0Components {
					if c.TxsMaybeDiscountedFee != nil {
						out = append(out, c.TxsMaybeDiscountedFee.Txs...)
					}
				}
			}
		case 1:
			if ph.ParallelTxsComponent != nil {
				for _, stage := range ph.ParallelTxsComponent.ExecutionStages {
					for _, cluster := range stage {
						out = append(out, cluster...)
					}
				}
			}
		}
	}
	return out
}

func inspectEnvelope(r *FeatureReport, env xdr.TransactionEnvelope) {
	r.EnvelopeTypes[env.Type.String()]++
	switch env.Type {
	case xdr.EnvelopeTypeEnvelopeTypeTxV0:
		tx := env.MustV0().Tx
		r.MuxedAccounts["KEY_TYPE_ED25519(V0)"]++
		for _, op := range tx.Operations {
			inspectOp(r, op)
		}
	case xdr.EnvelopeTypeEnvelopeTypeTx:
		tx := env.MustV1().Tx
		r.MuxedAccounts[tx.SourceAccount.Type.String()]++
		r.PreconditionTypes[tx.Cond.Type.String()]++
		if tx.Cond.Type == xdr.PreconditionTypePrecondV2 && tx.Cond.V2 != nil {
			for _, s := range tx.Cond.V2.ExtraSigners {
				r.SignerKeyTypes[s.Type.String()]++
			}
		}
		for _, op := range tx.Operations {
			inspectOp(r, op)
		}
	case xdr.EnvelopeTypeEnvelopeTypeTxFeeBump:
		fb := env.MustFeeBump().Tx
		r.MuxedAccounts[fb.FeeSource.Type.String()]++
		if fb.InnerTx.Type == xdr.EnvelopeTypeEnvelopeTypeTx && fb.InnerTx.V1 != nil {
			inner := fb.InnerTx.V1.Tx
			r.MuxedAccounts[inner.SourceAccount.Type.String()]++
			r.PreconditionTypes[inner.Cond.Type.String()]++
			if inner.Cond.Type == xdr.PreconditionTypePrecondV2 && inner.Cond.V2 != nil {
				for _, s := range inner.Cond.V2.ExtraSigners {
					r.SignerKeyTypes[s.Type.String()]++
				}
			}
			for _, op := range inner.Operations {
				inspectOp(r, op)
			}
		}
	}
}

func inspectOp(r *FeatureReport, op xdr.Operation) {
	if op.SourceAccount != nil {
		r.MuxedAccounts[op.SourceAccount.Type.String()]++
	}
	r.OperationTypes[op.Body.Type.String()]++
	if op.Body.Type == xdr.OperationTypeSetOptions && op.Body.SetOptionsOp != nil && op.Body.SetOptionsOp.Signer != nil {
		r.SignerKeyTypes[op.Body.SetOptionsOp.Signer.Key.Type.String()]++
	}
	if op.Body.Type == xdr.OperationTypePayment && op.Body.PaymentOp != nil {
		r.MuxedAccounts[op.Body.PaymentOp.Destination.Type.String()]++
	}
	if op.Body.Type == xdr.OperationTypeAccountMerge && op.Body.Destination != nil {
		r.MuxedAccounts[op.Body.Destination.Type.String()]++
	}
	if op.Body.Type == xdr.OperationTypePathPaymentStrictReceive && op.Body.PathPaymentStrictReceiveOp != nil {
		r.MuxedAccounts[op.Body.PathPaymentStrictReceiveOp.Destination.Type.String()]++
	}
	if op.Body.Type == xdr.OperationTypePathPaymentStrictSend && op.Body.PathPaymentStrictSendOp != nil {
		r.MuxedAccounts[op.Body.PathPaymentStrictSendOp.Destination.Type.String()]++
	}
}

func inspectTxProcessing(r *FeatureReport, res xdr.TransactionResultPair, meta xdr.TransactionMeta) {
	r.TxResultCodes[res.Result.Result.Code.String()]++
	if res.Result.Result.Code == xdr.TransactionResultCodeTxFeeBumpInnerSuccess ||
		res.Result.Result.Code == xdr.TransactionResultCodeTxFeeBumpInnerFailed {
		if res.Result.Result.InnerResultPair != nil {
			r.InnerResultCount++
		}
	}
	r.TransactionMetaVs[fmt.Sprintf("V%d", meta.V)]++
}
