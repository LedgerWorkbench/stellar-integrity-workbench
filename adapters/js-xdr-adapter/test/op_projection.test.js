import assert from "node:assert/strict";
import crypto from "node:crypto";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { spawnSync } from "node:child_process";
import test from "node:test";
import { xdr } from "@stellar/stellar-sdk";

import {
  CANONICAL_OPERATION_RESULT_CODES,
  CANONICAL_OPERATION_RESULT_TR_TYPES,
  CANONICAL_OPERATION_TYPES,
  CANONICAL_TRANSACTION_RESULT_CODES,
  RESULT_CODE_ENUM_BY_OP_TYPE,
  formatOperationResultEntry,
  mapOperationResultCode,
  mapOperationResultTrType,
  mapOperationType,
  mapTransactionResultCode,
} from "../src/op_enums.js";
import {
  MAX_OPERATION_PROJECTION_BYTES,
  MAX_PROJECTED_OPERATIONS_TOTAL,
  MAX_PROJECTED_OPERATION_TXS,
  OPERATION_PROJECTION_VERSION,
  buildOperationProjection,
} from "../src/op_projection.js";
import { decodeLedgerCloseMeta } from "../src/decoder.js";
import { AdapterError, EXIT_DECODE_ERROR, EXIT_OK } from "../src/protocol.js";

function makeAccount(byteVal) {
  return xdr.MuxedAccount.keyTypeEd25519(Buffer.alloc(32, byteVal));
}

function makeMuxedAccount(byteVal, id = 42n) {
  return xdr.MuxedAccount.keyTypeMuxedEd25519(
    new xdr.MuxedAccountMed25519({ id, ed25519: Buffer.alloc(32, byteVal) }),
  );
}

function makePaymentOp(sourceAccount = null) {
  return new xdr.Operation({
    sourceAccount,
    body: xdr.OperationBody.payment(
      new xdr.PaymentOp({
        destination: makeAccount(0x44),
        asset: xdr.Asset.assetTypeNative(),
        amount: 1000n,
      }),
    ),
  });
}

function makeTxV1Envelope(ops = [makePaymentOp()], muxed = false) {
  return xdr.TransactionEnvelope.envelopeTypeTx(
    new xdr.TransactionV1Envelope({
      tx: new xdr.Transaction({
        sourceAccount: muxed ? makeMuxedAccount(0x33) : makeAccount(0x33),
        fee: 100,
        seqNum: 1n,
        cond: xdr.Preconditions.precondNone(),
        memo: xdr.Memo.memoNone(),
        operations: ops,
        ext: xdr.TransactionExt.fromXdrObject({ v: 0 }),
      }),
      signatures: [],
    }),
  );
}

function makeTxV0Envelope(ops = [makePaymentOp()]) {
  return xdr.TransactionEnvelope.envelopeTypeTxV0(
    new xdr.TransactionV0Envelope({
      tx: new xdr.TransactionV0({
        sourceAccountEd25519: Buffer.alloc(32, 0x31),
        fee: 100,
        seqNum: 1n,
        timeBounds: null,
        memo: xdr.Memo.memoNone(),
        operations: ops,
        ext: xdr.TransactionV0Ext.fromXdrObject({ v: 0 }),
      }),
      signatures: [],
    }),
  );
}

function makeFeeBumpEnvelope(ops = [makePaymentOp()], muxedFee = true, muxedInner = true) {
  return xdr.TransactionEnvelope.envelopeTypeTxFeeBump(
    new xdr.FeeBumpTransactionEnvelope({
      tx: new xdr.FeeBumpTransaction({
        feeSource: muxedFee ? makeMuxedAccount(0x51, 7n) : makeAccount(0x51),
        fee: 200n,
        innerTx: xdr.FeeBumpTransactionInnerTx.envelopeTypeTx(
          new xdr.TransactionV1Envelope({
            tx: new xdr.Transaction({
              sourceAccount: muxedInner ? makeMuxedAccount(0x52, 8n) : makeAccount(0x52),
              fee: 100,
              seqNum: 1n,
              cond: xdr.Preconditions.precondNone(),
              memo: xdr.Memo.memoNone(),
              operations: ops,
              ext: xdr.TransactionExt.fromXdrObject({ v: 0 }),
            }),
            signatures: [],
          }),
        ),
        ext: xdr.FeeBumpTransactionExt.fromXdrObject({ v: 0 }),
      }),
      signatures: [],
    }),
  );
}

function makeTxResultPair(hashByte, resultArm) {
  return new xdr.TransactionResultPair({
    transactionHash: Buffer.alloc(32, hashByte),
    result: new xdr.TransactionResult({
      feeCharged: 100n,
      result: resultArm,
      ext: xdr.TransactionResultExt.fromXdrObject({ v: 0 }),
    }),
  });
}

function makeOpMeta(count) {
  const ops = [];
  for (let i = 0; i < count; i++) {
    ops.push(new xdr.OperationMeta({ changes: [] }));
  }
  return ops;
}

function makeTxMeta(version, opMetaCount) {
  const ops = makeOpMeta(opMetaCount);
  switch (version) {
    case 0:
      return xdr.TransactionMeta.operations(ops);
    case 1:
      return xdr.TransactionMeta.v1(
        new xdr.TransactionMetaV1({ txChanges: [], operations: ops }),
      );
    case 2:
      return xdr.TransactionMeta.v2(
        new xdr.TransactionMetaV2({
          txChangesBefore: [],
          operations: ops,
          txChangesAfter: [],
        }),
      );
    case 3:
      return xdr.TransactionMeta.v3(
        new xdr.TransactionMetaV3({
          ext: xdr.ExtensionPoint.fromXdrObject({ v: 0 }),
          txChangesBefore: [],
          operations: ops,
          txChangesAfter: [],
          sorobanMeta: null,
        }),
      );
    case 4:
      return xdr.TransactionMeta.v4(
        new xdr.TransactionMetaV4({
          ext: xdr.ExtensionPoint.fromXdrObject({ v: 0 }),
          txChangesBefore: [],
          operations: [],
          txChangesAfter: [],
          sorobanMeta: null,
          events: [],
          diagnosticEvents: [],
        }),
      );
    default:
      throw new Error(`unsupported test meta version ${version}`);
  }
}

function makeLedgerHeader(seq, protocolVersion, closeTimeSec) {
  const zeroHash = Buffer.alloc(32, 0x00);
  const prevHash = Buffer.alloc(32, 0x22);
  const hdrHash = Buffer.alloc(32, 0x11);
  return new xdr.LedgerHeaderHistoryEntry({
    hash: hdrHash,
    header: new xdr.LedgerHeader({
      ledgerVersion: protocolVersion,
      previousLedgerHash: prevHash,
      scpValue: new xdr.StellarValue({
        txSetHash: zeroHash,
        closeTime: BigInt(closeTimeSec),
        upgrades: [],
        ext: xdr.StellarValueExt.stellarValueBasic(),
      }),
      txSetResultHash: zeroHash,
      bucketListHash: zeroHash,
      ledgerSeq: seq,
      totalCoins: 1000n,
      feePool: 0n,
      inflationSeq: 0,
      idPool: 0n,
      baseFee: 100,
      baseReserve: 5000000,
      maxTxSetSize: 100,
      skipList: [zeroHash, zeroHash, zeroHash, zeroHash],
      ext: xdr.LedgerHeaderExt.fromXdrObject({ v: 0 }),
    }),
    ext: xdr.LedgerHeaderHistoryEntryExt.fromXdrObject({ v: 0 }),
  });
}

function makeLcmV0(envelopes, procs, seq = 100) {
  return xdr.LedgerCloseMeta.v0(
    new xdr.LedgerCloseMetaV0({
      ledgerHeader: makeLedgerHeader(seq, 19, 1700000000),
      txSet: new xdr.TransactionSet({
        previousLedgerHash: Buffer.alloc(32, 0x22),
        txs: envelopes,
      }),
      txProcessing: procs,
      upgradesProcessing: [],
      scpInfo: [],
    }),
  );
}

function makeLcmV1(phases, procs, seq = 200) {
  return xdr.LedgerCloseMeta.v1(
    new xdr.LedgerCloseMetaV1({
      ext: xdr.LedgerCloseMetaExt.fromXdrObject({ v: 0 }),
      ledgerHeader: makeLedgerHeader(seq, 20, 1700000100),
      txSet: xdr.GeneralizedTransactionSet.v1TxSet(
        new xdr.TransactionSetV1({
          previousLedgerHash: Buffer.alloc(32, 0x22),
          phases,
        }),
      ),
      txProcessing: procs,
      upgradesProcessing: [],
      scpInfo: [],
      totalByteSizeOfLiveSorobanState: 0n,
      evictedKeys: [],
      unused: [],
    }),
  );
}

function makeLcmV2(phases, procs, seq = 300) {
  return xdr.LedgerCloseMeta.v2(
    new xdr.LedgerCloseMetaV2({
      ext: xdr.LedgerCloseMetaExt.fromXdrObject({ v: 0 }),
      ledgerHeader: makeLedgerHeader(seq, 22, 1700000200),
      txSet: xdr.GeneralizedTransactionSet.v1TxSet(
        new xdr.TransactionSetV1({
          previousLedgerHash: Buffer.alloc(32, 0x22),
          phases,
        }),
      ),
      txProcessing: procs,
      upgradesProcessing: [],
      scpInfo: [],
      totalByteSizeOfLiveSorobanState: 0n,
      evictedKeys: [],
    }),
  );
}

test("exhaustive canonical enum mappings cover all 27 op types, 7 op result codes, 27 tr arms, and 20 tx result codes", () => {
  assert.equal(Object.keys(CANONICAL_OPERATION_TYPES).length, 27);
  assert.equal(Object.keys(CANONICAL_OPERATION_RESULT_CODES).length, 7);
  assert.equal(Object.keys(CANONICAL_OPERATION_RESULT_TR_TYPES).length, 27);
  assert.equal(Object.keys(RESULT_CODE_ENUM_BY_OP_TYPE).length, 27);
  assert.equal(Object.keys(CANONICAL_TRANSACTION_RESULT_CODES).length, 20);

  for (const opKey of Object.keys(CANONICAL_OPERATION_TYPES)) {
    assert.ok(mapOperationType(opKey));
    assert.ok(mapOperationResultTrType(opKey));
  }
  for (const opResKey of Object.keys(CANONICAL_OPERATION_RESULT_CODES)) {
    assert.ok(mapOperationResultCode(opResKey));
  }
  for (const txResKey of Object.keys(CANONICAL_TRANSACTION_RESULT_CODES)) {
    assert.ok(mapTransactionResultCode(txResKey));
  }

  assert.throws(() => mapOperationType("unknownOp"), (err) => {
    assert.ok(err instanceof AdapterError);
    assert.equal(err.exitCode, EXIT_DECODE_ERROR);
    assert.equal(err.code, "unknown_operation_type");
    return true;
  });
  assert.throws(() => mapOperationResultCode("opUnknown"), (err) => {
    assert.ok(err instanceof AdapterError);
    assert.equal(err.exitCode, EXIT_DECODE_ERROR);
    return true;
  });
  assert.throws(() => mapOperationResultTrType("trUnknown"), (err) => {
    assert.ok(err instanceof AdapterError);
    assert.equal(err.exitCode, EXIT_DECODE_ERROR);
    return true;
  });
  assert.throws(() => mapTransactionResultCode("txUnknown"), (err) => {
    assert.ok(err instanceof AdapterError);
    assert.equal(err.exitCode, EXIT_DECODE_ERROR);
    return true;
  });
});

test("formatOperationResultEntry formats non-inner and opINNER results", () => {
  assert.equal(
    formatOperationResultEntry(xdr.OperationResult.opBadAuth()),
    "opBAD_AUTH",
  );
  assert.equal(
    formatOperationResultEntry(
      xdr.OperationResult.opInner(
        xdr.OperationResultTr.payment(xdr.PaymentResult.paymentUnderfunded()),
      ),
    ),
    "opINNER:PAYMENT_RESULT:-2",
  );
  assert.equal(
    formatOperationResultEntry(
      xdr.OperationResult.opInner(
        xdr.OperationResultTr.invokeHostFunction(
          xdr.InvokeHostFunctionResult.invokeHostFunctionSuccess(Buffer.alloc(32, 0xaa)),
        ),
      ),
    ),
    "opINNER:INVOKE_HOST_FUNCTION_RESULT:0",
  );
});

test("projects V0, V1, V2 with fee-bump invariants, muxed counts, and meta V0..V4", () => {
  const opPay = xdr.OperationResult.opInner(
    xdr.OperationResultTr.payment(xdr.PaymentResult.paymentSuccess()),
  );
  const opBad = xdr.OperationResult.opBadAuth();

  // V0 with txV0 + feeBump + meta V0 & V1
  const lcmV0 = makeLcmV0(
    [makeTxV0Envelope([makePaymentOp(makeMuxedAccount(0x10))]), makeFeeBumpEnvelope()],
    [
      new xdr.TransactionResultMeta({
        result: makeTxResultPair(0x01, xdr.TransactionResultResult.txSuccess([opPay])),
        feeProcessing: [],
        txApplyProcessing: makeTxMeta(0, 1),
      }),
      new xdr.TransactionResultMeta({
        result: makeTxResultPair(
          0x02,
          xdr.TransactionResultResult.txFeeBumpInnerFailed(
            new xdr.InnerTransactionResultPair({
              transactionHash: Buffer.alloc(32, 0x09),
              result: new xdr.InnerTransactionResult({
                feeCharged: 50n,
                result: xdr.InnerTransactionResultResult.txFailed([opBad]),
                ext: xdr.TransactionResultExt.fromXdrObject({ v: 0 }),
              }),
            }),
          ),
        ),
        feeProcessing: [],
        txApplyProcessing: makeTxMeta(1, 0),
      }),
    ],
  );
  const decodedV0 = decodeLedgerCloseMeta(Buffer.from(lcmV0.toXDR()));
  const projV0 = buildOperationProjection(decodedV0);
  assert.equal(projV0.projection_version, OPERATION_PROJECTION_VERSION);
  assert.equal(projV0.outer_variant, 0);
  assert.equal(projV0.tx_set_summary.envelope_count, 2);
  assert.deepEqual(projV0.tx_set_summary.envelope_type_counts, {
    tx_v0: 1,
    tx: 0,
    fee_bump: 1,
  });
  // op source (1) + feeBump feeSource (1) + feeBump inner source (1) = 3
  assert.equal(projV0.tx_set_summary.muxed_source_count, 3);
  assert.deepEqual(projV0.tx_set_summary.op_type_counts, { PAYMENT: 2 });
  assert.equal(projV0.tx_processing.length, 2);
  assert.equal(projV0.tx_processing[0].has_inner_result, false);
  assert.equal(projV0.tx_processing[0].inner_tx_result_code, null);
  assert.equal(projV0.tx_processing[0].tx_meta_version, 0);
  assert.equal(projV0.tx_processing[0].op_meta_count, 1);
  assert.deepEqual(projV0.tx_processing[0].op_result_codes, ["opINNER:PAYMENT_RESULT:0"]);
  assert.equal(projV0.tx_processing[1].tx_result_code, "txFEE_BUMP_INNER_FAILED");
  assert.equal(projV0.tx_processing[1].has_inner_result, true);
  assert.equal(projV0.tx_processing[1].inner_tx_result_code, "txFAILED");
  assert.equal(projV0.tx_processing[1].tx_meta_version, 1);
  assert.equal(projV0.tx_processing[1].op_meta_count, 0);
  assert.deepEqual(projV0.tx_processing[1].op_result_codes, ["opBAD_AUTH"]);

  // V1 with v0Components + meta V2 & V3
  const lcmV1 = makeLcmV1(
    [
      xdr.TransactionPhase.v0Components([
        xdr.TxSetComponent.txsetCompTxsMaybeDiscountedFee(
          new xdr.TxSetComponentTxsMaybeDiscountedFee({
            baseFee: null,
            txs: [makeTxV1Envelope([makePaymentOp()], true)],
          }),
        ),
      ]),
    ],
    [
      new xdr.TransactionResultMeta({
        result: makeTxResultPair(0x03, xdr.TransactionResultResult.txSuccess([opPay])),
        feeProcessing: [],
        txApplyProcessing: makeTxMeta(3, 2),
      }),
    ],
  );
  const projV1 = buildOperationProjection(decodeLedgerCloseMeta(Buffer.from(lcmV1.toXDR())));
  assert.equal(projV1.outer_variant, 1);
  assert.equal(projV1.tx_set_summary.envelope_type_counts.tx, 1);
  assert.equal(projV1.tx_set_summary.muxed_source_count, 1);
  assert.equal(projV1.tx_processing[0].tx_meta_version, 3);
  assert.equal(projV1.tx_processing[0].op_meta_count, 2);

  // V2 with parallelTxsComponent + meta V4
  const lcmV2 = makeLcmV2(
    [
      xdr.TransactionPhase.parallelTxsComponent(
        new xdr.ParallelTxsComponent({
          baseFee: null,
          executionStages: [[[makeTxV1Envelope([makePaymentOp()], false)]]],
        }),
      ),
    ],
    [
      new xdr.TransactionResultMetaV1({
        ext: xdr.ExtensionPoint.fromXdrObject({ v: 0 }),
        result: makeTxResultPair(0x04, xdr.TransactionResultResult.txBadSeq()),
        feeProcessing: [],
        txApplyProcessing: makeTxMeta(4, 0),
        postTxApplyFeeProcessing: [],
      }),
    ],
  );
  const projV2 = buildOperationProjection(decodeLedgerCloseMeta(Buffer.from(lcmV2.toXDR())));
  assert.equal(projV2.outer_variant, 2);
  assert.equal(projV2.tx_processing[0].tx_result_code, "txBAD_SEQ");
  assert.equal(projV2.tx_processing[0].tx_meta_version, 4);
  assert.equal(projV2.tx_processing[0].op_meta_count, 0);
  assert.deepEqual(projV2.tx_processing[0].op_result_codes, []);
});

test("enforces 32/33 tx_set and tx_processing bounds before summary/processing traversal", () => {
  const envs32 = [];
  const procs32 = [];
  for (let i = 0; i < MAX_PROJECTED_OPERATION_TXS; i++) {
    envs32.push(makeTxV1Envelope([]));
    procs32.push(
      new xdr.TransactionResultMeta({
        result: makeTxResultPair(i, xdr.TransactionResultResult.txSuccess([])),
        feeProcessing: [],
        txApplyProcessing: makeTxMeta(0, 0),
      }),
    );
  }
  const lcm32 = makeLcmV0(envs32, procs32);
  const proj32 = buildOperationProjection(decodeLedgerCloseMeta(Buffer.from(lcm32.toXDR())));
  assert.equal(proj32.tx_set_summary.envelope_count, 32);
  assert.equal(proj32.tx_processing.length, 32);

  // More than 32 envelopes (40) with 32 tx_processing entries across V0, V1, and V2: accepted & full envelope count preserved
  const envs40 = [...envs32, ...Array.from({ length: 8 }, () => makeTxV1Envelope([]))];
  const decoded40V0 = {
    outerVariant: 0,
    meta: {
      ...decodeLedgerCloseMeta(Buffer.from(lcm32.toXDR())).meta,
      txSet: {
        ...decodeLedgerCloseMeta(Buffer.from(lcm32.toXDR())).meta.txSet,
        txs: envs40,
      },
    },
  };
  const proj40V0 = buildOperationProjection(decoded40V0);
  assert.equal(proj40V0.tx_set_summary.envelope_count, 40);
  assert.equal(proj40V0.tx_set_summary.envelope_type_counts.tx, 40);
  assert.equal(proj40V0.tx_processing.length, 32);

  const procs40V1 = [
    ...procs32,
    ...Array.from({ length: 8 }, (_, i) =>
      new xdr.TransactionResultMeta({
        result: makeTxResultPair(32 + i, xdr.TransactionResultResult.txSuccess([])),
        feeProcessing: [],
        txApplyProcessing: makeTxMeta(0, 0),
      }),
    ),
  ];
  const decoded40V1Full = decodeLedgerCloseMeta(
    Buffer.from(
      makeLcmV1(
        [
          xdr.TransactionPhase.v0Components([
            xdr.TxSetComponent.txsetCompTxsMaybeDiscountedFee(
              new xdr.TxSetComponentTxsMaybeDiscountedFee({
                baseFee: null,
                txs: envs40,
              }),
            ),
          ]),
        ],
        procs40V1,
      ).toXDR(),
    ),
  );
  const decoded40V1 = {
    outerVariant: 1,
    meta: {
      ...decoded40V1Full.meta,
      txProcessing: decoded40V1Full.meta.txProcessing.slice(0, 32),
    },
  };
  const proj40V1 = buildOperationProjection(decoded40V1);
  assert.equal(proj40V1.tx_set_summary.envelope_count, 40);
  assert.equal(proj40V1.tx_set_summary.envelope_type_counts.tx, 40);
  assert.equal(proj40V1.tx_processing.length, 32);

  const procs40V2 = Array.from({ length: 40 }, (_, i) =>
    new xdr.TransactionResultMetaV1({
      ext: xdr.ExtensionPoint.fromXdrObject({ v: 0 }),
      result: makeTxResultPair(i, xdr.TransactionResultResult.txSuccess([])),
      feeProcessing: [],
      txApplyProcessing: makeTxMeta(4, 0),
      postTxApplyFeeProcessing: [],
    }),
  );
  const decoded40V2Full = decodeLedgerCloseMeta(
    Buffer.from(
      makeLcmV2(
        [
          xdr.TransactionPhase.parallelTxsComponent(
            new xdr.ParallelTxsComponent({
              baseFee: null,
              executionStages: [[envs40]],
            }),
          ),
        ],
        procs40V2,
      ).toXDR(),
    ),
  );
  const decoded40V2 = {
    outerVariant: 2,
    meta: {
      ...decoded40V2Full.meta,
      txProcessing: decoded40V2Full.meta.txProcessing.slice(0, 32),
    },
  };
  const proj40V2 = buildOperationProjection(decoded40V2);
  assert.equal(proj40V2.tx_set_summary.envelope_count, 40);
  assert.equal(proj40V2.tx_set_summary.envelope_type_counts.tx, 40);
  assert.equal(proj40V2.tx_processing.length, 32);

  // 33 envelopes + 33 procs: summary runs, but tx_processing rejects BEFORE onTxProcessingStart
  const envs33 = [...envs32, makeTxV1Envelope([])];
  const procs33 = [
    ...procs32,
    new xdr.TransactionResultMeta({
      result: makeTxResultPair(33, xdr.TransactionResultResult.txSuccess([])),
      feeProcessing: [],
      txApplyProcessing: makeTxMeta(0, 0),
    }),
  ];
  const lcm33Env = makeLcmV0(envs33, procs33);
  let summaryCalled = false;
  let procCalled = false;
  assert.throws(
    () =>
      buildOperationProjection(decodeLedgerCloseMeta(Buffer.from(lcm33Env.toXDR())), {
        onSummaryStart: () => {
          summaryCalled = true;
        },
        onTxProcessingStart: () => {
          procCalled = true;
        },
      }),
    (err) => {
      assert.ok(err instanceof AdapterError);
      assert.equal(err.exitCode, EXIT_DECODE_ERROR);
      assert.equal(err.code, "projection_limit_exceeded");
      return true;
    },
  );
  assert.equal(summaryCalled, true);
  assert.equal(procCalled, false);

  // 32 envelopes in tx_set, 33 entries in tx_processing (direct decoded object) must fail before onTxProcessingStart
  const decoded32 = decodeLedgerCloseMeta(Buffer.from(lcm32.toXDR()));
  const decoded33Proc = {
    outerVariant: 0,
    meta: {
      ...decoded32.meta,
      txProcessing: [
        ...decoded32.meta.txProcessing,
        decoded32.meta.txProcessing[0],
      ],
    },
  };
  let procCalled2 = false;
  assert.throws(
    () =>
      buildOperationProjection(decoded33Proc, {
        onTxProcessingStart: () => {
          procCalled2 = true;
        },
      }),
    (err) => {
      assert.ok(err instanceof AdapterError);
      assert.equal(err.exitCode, EXIT_DECODE_ERROR);
      assert.equal(err.code, "projection_limit_exceeded");
      return true;
    },
  );
  assert.equal(procCalled2, false);
});

test("enforces MaxProjectedOperationsTotal (200/201) and MaxOperationProjectionBytes (24576)", () => {
  const opSuccess = xdr.OperationResult.opInner(
    xdr.OperationResultTr.payment(xdr.PaymentResult.paymentSuccess()),
  );
  // 20 txs * 10 ops = 200 ops -> accepted
  const envs200 = [];
  const procs200 = [];
  for (let i = 0; i < 20; i++) {
    const ops = Array.from({ length: 10 }, () => makePaymentOp());
    const opResults = Array.from({ length: 10 }, () => opSuccess);
    envs200.push(makeTxV1Envelope(ops));
    procs200.push(
      new xdr.TransactionResultMeta({
        result: makeTxResultPair(i, xdr.TransactionResultResult.txSuccess(opResults)),
        feeProcessing: [],
        txApplyProcessing: makeTxMeta(0, 10),
      }),
    );
  }
  const lcm200 = makeLcmV0(envs200, procs200);
  const proj200 = buildOperationProjection(decodeLedgerCloseMeta(Buffer.from(lcm200.toXDR())));
  assert.equal(proj200.tx_processing.length, 20);
  const totalOps = proj200.tx_processing.reduce(
    (acc, entry) => acc + entry.op_result_codes.length,
    0,
  );
  assert.equal(totalOps, MAX_PROJECTED_OPERATIONS_TOTAL);

  // 201 ops (ordinary) -> rejected during preflight before mapping/array construction
  const envs201 = [...envs200, makeTxV1Envelope([makePaymentOp()])];
  const procs201 = [
    ...procs200,
    new xdr.TransactionResultMeta({
      result: makeTxResultPair(21, xdr.TransactionResultResult.txSuccess([opSuccess])),
      feeProcessing: [],
      txApplyProcessing: makeTxMeta(0, 1),
    }),
  ];
  const lcm201 = makeLcmV0(envs201, procs201);
  let mappingStartedOrdinary = false;
  assert.throws(
    () =>
      buildOperationProjection(decodeLedgerCloseMeta(Buffer.from(lcm201.toXDR())), {
        onTxResultMappingStart: () => {
          mappingStartedOrdinary = true;
        },
      }),
    (err) => {
      assert.ok(err instanceof AdapterError);
      assert.equal(err.code, "projection_limit_exceeded");
      return true;
    },
  );
  assert.equal(mappingStartedOrdinary, false);

  // Mixed ordinary (190 ops) + txBAD_SEQ (0 ops) + fee-bump inner (10 ops) = 200 ops -> accepted;
  // adding 1 more op via fee-bump inner = 201 ops -> rejected before mapping
  const makeFeeBumpInnerRes = (opResults) =>
    xdr.TransactionResultResult.txFeeBumpInnerSuccess(
      new xdr.InnerTransactionResultPair({
        transactionHash: Buffer.alloc(32, 0xaa),
        result: new xdr.InnerTransactionResult({
          feeCharged: 50n,
          result: xdr.InnerTransactionResultResult.txSuccess(opResults),
          ext: xdr.TransactionResultExt.fromXdrObject({ v: 0 }),
        }),
      }),
    );

  const envsMixed200 = [
    ...envs200.slice(0, 19),
    makeTxV1Envelope([]),
    makeFeeBumpEnvelope(Array.from({ length: 10 }, () => makePaymentOp())),
  ];
  const procsMixed200 = [
    ...procs200.slice(0, 19),
    new xdr.TransactionResultMeta({
      result: makeTxResultPair(19, xdr.TransactionResultResult.txBadSeq()),
      feeProcessing: [],
      txApplyProcessing: makeTxMeta(0, 0),
    }),
    new xdr.TransactionResultMeta({
      result: makeTxResultPair(
        20,
        makeFeeBumpInnerRes(Array.from({ length: 10 }, () => opSuccess)),
      ),
      feeProcessing: [],
      txApplyProcessing: makeTxMeta(0, 10),
    }),
  ];
  const lcmMixed200 = makeLcmV0(envsMixed200, procsMixed200);
  let mappingStartedMixed200 = false;
  const projMixed200 = buildOperationProjection(
    decodeLedgerCloseMeta(Buffer.from(lcmMixed200.toXDR())),
    {
      onTxResultMappingStart: () => {
        mappingStartedMixed200 = true;
      },
    },
  );
  assert.equal(mappingStartedMixed200, true);
  assert.equal(
    projMixed200.tx_processing.reduce((acc, e) => acc + e.op_result_codes.length, 0),
    200,
  );

  const envsMixed201 = [
    ...envs200.slice(0, 19),
    makeTxV1Envelope([]),
    makeFeeBumpEnvelope(Array.from({ length: 11 }, () => makePaymentOp())),
  ];
  const procsMixed201 = [
    ...procs200.slice(0, 19),
    new xdr.TransactionResultMeta({
      result: makeTxResultPair(19, xdr.TransactionResultResult.txBadSeq()),
      feeProcessing: [],
      txApplyProcessing: makeTxMeta(0, 0),
    }),
    new xdr.TransactionResultMeta({
      result: makeTxResultPair(
        20,
        makeFeeBumpInnerRes(Array.from({ length: 11 }, () => opSuccess)),
      ),
      feeProcessing: [],
      txApplyProcessing: makeTxMeta(0, 11),
    }),
  ];
  const lcmMixed201 = makeLcmV0(envsMixed201, procsMixed201);
  let mappingStartedFeeBump201 = false;
  assert.throws(
    () =>
      buildOperationProjection(decodeLedgerCloseMeta(Buffer.from(lcmMixed201.toXDR())), {
        onTxResultMappingStart: () => {
          mappingStartedFeeBump201 = true;
        },
      }),
    (err) => {
      assert.ok(err instanceof AdapterError);
      assert.equal(err.code, "projection_limit_exceeded");
      return true;
    },
  );
  assert.equal(mappingStartedFeeBump201, false);

  // Byte budget > 24576: 25 txs * 8 long op result strings (~38 chars each -> > 24 KiB)
  const longOpRes = xdr.OperationResult.opInner(
    xdr.OperationResultTr.beginSponsoringFutureReserves(
      xdr.BeginSponsoringFutureReservesResult.beginSponsoringFutureReservesSuccess(),
    ),
  );
  const envsBig = [];
  const procsBig = [];
  for (let i = 0; i < 25; i++) {
    const ops = Array.from({ length: 8 }, () => makePaymentOp());
    const opResults = Array.from({ length: 8 }, () => longOpRes);
    envsBig.push(makeTxV1Envelope(ops));
    procsBig.push(
      new xdr.TransactionResultMeta({
        result: makeTxResultPair(i, xdr.TransactionResultResult.txSuccess(opResults)),
        feeProcessing: [],
        txApplyProcessing: makeTxMeta(0, 8),
      }),
    );
  }
  const lcmBig = makeLcmV0(envsBig, procsBig);
  assert.throws(
    () =>
      buildOperationProjection(decodeLedgerCloseMeta(Buffer.from(lcmBig.toXDR())), {
        maxBytes: 1024,
      }),
    (err) => {
      assert.ok(err instanceof AdapterError);
      assert.equal(err.code, "projection_limit_exceeded");
      assert.match(err.message, /1024/);
      return true;
    },
  );
  assert.equal(MAX_OPERATION_PROJECTION_BYTES, 24576);
});

test("CLI executes decode_ledger_operations end-to-end and preserves decode_ledger_meta", () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "js-xdr-ops1-cli-"));
  const lcm = makeLcmV0([makeTxV1Envelope([makePaymentOp()])], [
    new xdr.TransactionResultMeta({
      result: makeTxResultPair(
        0x05,
        xdr.TransactionResultResult.txSuccess([
          xdr.OperationResult.opInner(
            xdr.OperationResultTr.payment(xdr.PaymentResult.paymentSuccess()),
          ),
        ]),
      ),
      feeProcessing: [],
      txApplyProcessing: makeTxMeta(0, 1),
    }),
  ]);
  const xdrBytes = Buffer.from(lcm.toXDR());
  const xdrPath = path.join(dir, "ledger.xdr");
  fs.writeFileSync(xdrPath, xdrBytes);
  const sha256 = crypto.createHash("sha256").update(xdrBytes).digest("hex");

  const runCli = (operation) =>
    spawnSync(process.execPath, [path.resolve("src/index.js")], {
      input: JSON.stringify({
        schema_version: "1",
        run_id: "run-ops1",
        case_id: "case-ops1",
        operation,
        input_path: xdrPath,
        input_format: "LedgerCloseMeta",
        input_sha256: sha256,
        target: {
          adapter_id: "js-xdr",
          adapter_version: "0.1.0",
          sdk_version: "17.4.0",
        },
        limits: {
          timeout_ms: 5000,
          max_input_bytes: 1048576,
          max_output_bytes: 1048576,
        },
      }),
      encoding: "utf8",
    });

  const opsOut = runCli("decode_ledger_operations");
  assert.equal(opsOut.status, EXIT_OK, opsOut.stderr);
  assert.equal(opsOut.stderr, "");
  const opsRes = JSON.parse(opsOut.stdout);
  assert.equal(opsRes.schema_version, "1");
  assert.equal(opsRes.execution.status, "completed");
  assert.equal(opsRes.decode.status, "success");
  assert.equal(opsRes.semantic_projection.projection_version, "ops-1");
  assert.deepEqual(opsRes.semantic_projection.tx_processing[0].op_result_codes, [
    "opINNER:PAYMENT_RESULT:0",
  ]);

  const v1Out = runCli("decode_ledger_meta");
  assert.equal(v1Out.status, EXIT_OK, v1Out.stderr);
  const v1Res = JSON.parse(v1Out.stdout);
  assert.equal(v1Res.semantic_projection.projection_version, "1");
  assert.equal(v1Res.semantic_projection.transactions.successful, 1);

  fs.rmSync(dir, { recursive: true, force: true });
});
