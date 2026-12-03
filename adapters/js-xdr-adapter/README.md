# JavaScript XDR Adapter (`js-xdr`)

Implements Adapter Process Protocol v1 for Stellar Integrity Workbench using the official JavaScript Stellar SDK.

## Runtime and Pinned Dependencies

- **Node.js:** `v24.21.0` (Node 24 Active LTS; requires Node >= 24)
- **Package Manager:** `npm` (`npm ci` for reproducible installation from `package-lock.json`)
- **Pinned SDK:** `@stellar/stellar-sdk@17.4.0` (exact pin, no caret/floating ranges)

## Verified `@stellar/stellar-sdk@17.4.0` APIs

- `xdr.LedgerCloseMeta.fromXdr(Uint8Array)`
- Outer union discriminant switching (`"v0"`, `"v1"`, `"v2"`)
- `LedgerHeaderHistoryEntry.hash` and `LedgerHeader` (`ledgerSeq`, `ledgerVersion`, `previousLedgerHash`, `scpValue.closeTime` range-checked from `bigint`)
- `txProcessing` result pairs (`result.transactionHash` via `BytesValue.toBytes()`, `result.result.result.type` counting `txSuccess` and `txFeeBumpInnerSuccess` as successful, matching Go `ingest/ledger.TransactionCounts`)
- `txSet` envelope-count cross-checks across `TransactionSet` (V0) and `GeneralizedTransactionSet.v1TxSet.phases` (`v0Components` and `parallelTxsComponent`)
- `decode_ledger_operations` (`ops-1`) projection (`src/op_enums.js`, `src/op_projection.js`): exhaustive canonical mappings (`OperationType` `0..26`, `OperationResultCode` `-6..0`, `OperationResultTr` `0..26`, `TransactionResultCode` `-18..1`), fee-bump `innerResultPair` handling, independent `TransactionMeta` `V0`–`V4` `op_meta_count`, and strict `32`-tx / `200`-op / `24576`-byte bounds without truncation

## Running Locally

```bash
cd adapters/js-xdr-adapter
npm ci
npm run check
npm test
```

## Limitations

- Invoked in production only via `workbench-worker` / `internal/adapter.ProcessRunner` using a trusted `node` binary and fixed entry-point path (`src/index.js`).
- Does not support network access or arbitrary CLI arguments.
