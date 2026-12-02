import assert from "node:assert/strict";
import crypto from "node:crypto";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { spawnSync } from "node:child_process";
import test from "node:test";
import { xdr } from "@stellar/stellar-sdk";

import {
  ADAPTER_ID,
  ADAPTER_VERSION,
  AdapterError,
  EXIT_DECODE_ERROR,
  EXIT_INPUT_ERROR,
  EXIT_OK,
  PROTOCOL_VERSION,
  SDK_VERSION,
  loadAndVerifyInput,
  parseAndValidateRequest,
} from "../src/protocol.js";
import { decodeLedgerCloseMeta } from "../src/decoder.js";
import {
  buildSemanticProjection,
  canonicalProjectionHash,
  canonicalProjectionJSON,
} from "../src/projection.js";

function makeTxResultPair(hashByte, resultArm) {
  const hash = Buffer.alloc(32, hashByte);
  return new xdr.TransactionResultPair({
    transactionHash: hash,
    result: new xdr.TransactionResult({
      feeCharged: 100n,
      result: resultArm,
      ext: xdr.TransactionResultExt.fromXdrObject({ v: 0 }),
    }),
  });
}

function makeTxEnvelope() {
  const pk = Buffer.alloc(32, 0x33);
  return xdr.TransactionEnvelope.envelopeTypeTx(
    new xdr.TransactionV1Envelope({
      tx: new xdr.Transaction({
        sourceAccount: xdr.MuxedAccount.keyTypeEd25519(pk),
        fee: 100,
        seqNum: 1n,
        cond: xdr.Preconditions.precondNone(),
        memo: xdr.Memo.memoNone(),
        operations: [],
        ext: xdr.TransactionExt.fromXdrObject({ v: 0 }),
      }),
      signatures: [],
    }),
  );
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

function makeSyntheticV0(seq, txCount) {
  const txs = [];
  const txProcessing = [];
  for (let i = 0; i < txCount; i++) {
    txs.push(makeTxEnvelope());
    const arm =
      i % 2 === 0
        ? xdr.TransactionResultResult.txSuccess([])
        : xdr.TransactionResultResult.txFailed([]);
    txProcessing.push(
      new xdr.TransactionResultMeta({
        result: makeTxResultPair((i + 1) & 0xff, arm),
        feeProcessing: [],
        txApplyProcessing: xdr.TransactionMeta.fromXdrObject({ v: 0, operations: [] }),
      }),
    );
  }
  const lcm = xdr.LedgerCloseMeta.v0(
    new xdr.LedgerCloseMetaV0({
      ledgerHeader: makeLedgerHeader(seq, 20, 1700000000),
      txSet: new xdr.TransactionSet({ previousLedgerHash: Buffer.alloc(32, 0x22), txs }),
      txProcessing,
      upgradesProcessing: [],
      scpInfo: [],
    }),
  );
  return Buffer.from(lcm.toXdr());
}

function makeSyntheticV1(seq, txResults) {
  const txs = txResults.map(() => makeTxEnvelope());
  const txProcessing = txResults.map((arm, idx) =>
    new xdr.TransactionResultMeta({
      result: makeTxResultPair((idx + 1) & 0xff, arm),
      feeProcessing: [],
      txApplyProcessing: xdr.TransactionMeta.fromXdrObject({ v: 0, operations: [] }),
    }),
  );
  const lcm = xdr.LedgerCloseMeta.v1(
    new xdr.LedgerCloseMetaV1({
      ext: xdr.LedgerCloseMetaExt.fromXdrObject({ v: 0 }),
      ledgerHeader: makeLedgerHeader(seq, 21, 1700000100),
      txSet: xdr.GeneralizedTransactionSet.v1TxSet(
        new xdr.TransactionSetV1({
          previousLedgerHash: Buffer.alloc(32, 0x22),
          phases: [
            xdr.TransactionPhase.v0Components([
              xdr.TxSetComponent.txsetCompTxsMaybeDiscountedFee(
                new xdr.TxSetComponentTxsMaybeDiscountedFee({ baseFee: null, txs }),
              ),
            ]),
          ],
        }),
      ),
      txProcessing,
      upgradesProcessing: [],
      scpInfo: [],
      totalByteSizeOfLiveSorobanState: 0n,
      evictedKeys: [],
      unused: [],
    }),
  );
  return Buffer.from(lcm.toXdr());
}

function makeSyntheticV2(seq, txCount) {
  const txs = [];
  const txProcessing = [];
  for (let i = 0; i < txCount; i++) {
    txs.push(makeTxEnvelope());
    const arm =
      i === 0
        ? xdr.TransactionResultResult.txFeeBumpInnerSuccess(
            new xdr.InnerTransactionResultPair({
              transactionHash: Buffer.alloc(32, 0xaa),
              result: new xdr.InnerTransactionResult({
                feeCharged: 100n,
                result: xdr.InnerTransactionResultResult.txSuccess([]),
                ext: xdr.InnerTransactionResultExt.fromXdrObject({ v: 0 }),
              }),
            }),
          )
        : xdr.TransactionResultResult.txSuccess([]);
    txProcessing.push(
      new xdr.TransactionResultMetaV1({
        ext: xdr.ExtensionPoint.fromXdrObject({ v: 0 }),
        result: makeTxResultPair((i + 1) & 0xff, arm),
        feeProcessing: [],
        txApplyProcessing: xdr.TransactionMeta.fromXdrObject({ v: 0, operations: [] }),
        postTxApplyFeeProcessing: [],
      }),
    );
  }
  const lcm = xdr.LedgerCloseMeta.v2(
    new xdr.LedgerCloseMetaV2({
      ext: xdr.LedgerCloseMetaExt.fromXdrObject({ v: 0 }),
      ledgerHeader: makeLedgerHeader(seq, 23, 1700000200),
      txSet: xdr.GeneralizedTransactionSet.v1TxSet(
        new xdr.TransactionSetV1({
          previousLedgerHash: Buffer.alloc(32, 0x22),
          phases: [
            xdr.TransactionPhase.parallelTxsComponent(
              new xdr.ParallelTxsComponent({
                baseFee: null,
                executionStages: [[txs]],
              }),
            ),
          ],
        }),
      ),
      txProcessing,
      upgradesProcessing: [],
      scpInfo: [],
      totalByteSizeOfLiveSorobanState: 0n,
      evictedKeys: [],
    }),
  );
  return Buffer.from(lcm.toXdr());
}

function validRequest(inputPath, sha256) {
  return {
    schema_version: PROTOCOL_VERSION,
    run_id: "run_js_test_01",
    case_id: "case_js_test_01",
    operation: "decode_ledger_meta",
    input_path: inputPath,
    input_format: "LedgerCloseMeta",
    input_sha256: sha256,
    target: {
      adapter_id: ADAPTER_ID,
      adapter_version: ADAPTER_VERSION,
      sdk_version: SDK_VERSION,
    },
    limits: {
      timeout_ms: 10000,
      max_input_bytes: 1048576,
      max_output_bytes: 1048576,
    },
  };
}

test("protocol validation rejects malformed, unknown fields, trailing JSON, wrong version/identity", () => {
  const base = validRequest("/tmp/in.xdr", "a".repeat(64));
  assert.equal(parseAndValidateRequest(JSON.stringify(base)).run_id, "run_js_test_01");

  assert.throws(() => parseAndValidateRequest("{bad"), AdapterError);
  assert.throws(() => parseAndValidateRequest(JSON.stringify(base) + "{}"), AdapterError);
  assert.throws(
    () => parseAndValidateRequest(JSON.stringify({ ...base, extra: true })),
    (err) => err.code === "unknown_field",
  );
  assert.throws(
    () => parseAndValidateRequest(JSON.stringify({ ...base, schema_version: "2" })),
    (err) => err.code === "unsupported_protocol_version",
  );
  assert.throws(
    () =>
      parseAndValidateRequest(
        JSON.stringify({ ...base, target: { ...base.target, adapter_id: "go-ingest" } }),
      ),
    (err) => err.code === "adapter_identity_mismatch",
  );
  assert.throws(
    () =>
      parseAndValidateRequest(
        JSON.stringify({ ...base, target: { ...base.target, sdk_version: "17.0.0" } }),
      ),
    (err) => err.code === "adapter_identity_mismatch",
  );
});

test("input loader rejects missing, symlink, oversized, and hash-mismatched files", () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "siw-js-test-"));
  try {
    const file = path.join(dir, "input.xdr");
    const payload = Buffer.from("hello-xdr");
    fs.writeFileSync(file, payload);
    const sha = crypto.createHash("sha256").update(payload).digest("hex");

    assert.equal(loadAndVerifyInput(file, 1024, sha).sha256, sha);
    assert.throws(() => loadAndVerifyInput(path.join(dir, "missing.xdr"), 1024, sha), (e) => e.exitCode === EXIT_INPUT_ERROR);
    assert.throws(() => loadAndVerifyInput(file, 4, sha), (e) => e.code === "input_too_large");
    assert.throws(() => loadAndVerifyInput(file, 1024, "b".repeat(64)), (e) => e.code === "input_sha256_mismatch");

    const link = path.join(dir, "link.xdr");
    fs.symlinkSync(file, link);
    assert.throws(() => loadAndVerifyInput(link, 1024, sha), (e) => e.code === "input_not_regular_file");
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});

test("decoder rejects truncated, malformed, and unsupported outer variants", () => {
  assert.throws(() => decodeLedgerCloseMeta(Buffer.from([0, 1])), (e) => e.decodeStatus === "invalid_input");
  const badVar = Buffer.alloc(8, 0);
  badVar.writeInt32BE(9, 0);
  assert.throws(() => decodeLedgerCloseMeta(badVar), (e) => e.decodeStatus === "unsupported_type");
  assert.throws(
    () => decodeLedgerCloseMeta(Buffer.from([0, 0, 0, 1, 0xff, 0xff])),
    (e) => e.decodeStatus === "invalid_input" && e.exitCode === EXIT_DECODE_ERROR,
  );
});

test("decodes V0, V1, V2, counts txFeeBumpInnerSuccess, and handles 256/257 boundary", () => {
  const v0Bytes = makeSyntheticV0(10, 2);
  const p0 = buildSemanticProjection(decodeLedgerCloseMeta(v0Bytes));
  assert.equal(p0.outer_variant, 0);
  assert.equal(p0.transactions.total, 2);
  assert.equal(p0.transactions.successful, 1);
  assert.equal(p0.transactions.failed, 1);
  assert.equal(p0.transactions.hashes_truncated, false);

  const v1Bytes = makeSyntheticV1(20, [
    xdr.TransactionResultResult.txSuccess([]),
    xdr.TransactionResultResult.txBadSeq(),
  ]);
  const p1 = buildSemanticProjection(decodeLedgerCloseMeta(v1Bytes));
  assert.equal(p1.outer_variant, 1);
  assert.equal(p1.transactions.successful, 1);
  assert.equal(p1.transactions.failed, 1);

  const v2Bytes = makeSyntheticV2(30, 257);
  const p2 = buildSemanticProjection(decodeLedgerCloseMeta(v2Bytes));
  assert.equal(p2.outer_variant, 2);
  assert.equal(p2.transactions.total, 257);
  assert.equal(p2.transactions.successful, 257);
  assert.equal(p2.transactions.hashes.length, 256);
  assert.equal(p2.transactions.hashes_truncated, true);
  assert.match(canonicalProjectionHash(p2), /^[0-9a-f]{64}$/);
  assert.ok(canonicalProjectionJSON(p2).includes('"hashes_truncated":true'));
});

test("CLI process executes end-to-end over stdin/stdout with clean stderr separation", () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), "siw-js-cli-"));
  try {
    const xdrBytes = makeSyntheticV1(555, []);
    const file = path.join(dir, "input.xdr");
    fs.writeFileSync(file, xdrBytes);
    const sha = crypto.createHash("sha256").update(xdrBytes).digest("hex");
    const req = validRequest(file, sha);

    const proc = spawnSync(process.execPath, ["src/index.js"], {
      cwd: path.resolve(import.meta.dirname, ".."),
      input: JSON.stringify(req),
      encoding: "utf8",
    });
    assert.equal(proc.status, EXIT_OK, proc.stderr);
    const res = JSON.parse(proc.stdout.trim());
    assert.equal(res.execution.status, "completed");
    assert.equal(res.decode.status, "success");
    assert.equal(res.semantic_projection.ledger.sequence, 555);
    assert.deepEqual(res.semantic_projection.transactions.hashes, []);
  } finally {
    fs.rmSync(dir, { recursive: true, force: true });
  }
});
