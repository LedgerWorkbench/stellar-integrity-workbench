import { AdapterError, EXIT_DECODE_ERROR } from "./protocol.js";
import { bytesValueToLowerHex, safeBigIntToNumber } from "./projection.js";
import {
  formatOperationResultEntry,
  mapOperationType,
  mapTransactionResultCode,
} from "./op_enums.js";

export const OPERATION_PROJECTION_VERSION = "ops-1";
export const MAX_PROJECTED_OPERATION_TXS = 32;
export const MAX_PROJECTED_OPERATIONS_TOTAL = 200;
export const MAX_OPERATION_PROJECTION_BYTES = 24576;

/**
 * Builds a deterministic OperationSemanticProjection ("ops-1") from a
 * decoded LedgerCloseMeta object without requiring network_passphrase.
 *
 * @param {object} decoded - { outerVariant, meta } from decodeLedgerCloseMeta
 * @param {object} [observers] - optional test hooks { onSummaryStart, onTxProcessingStart }
 */
export function buildOperationProjection(decoded, observers = undefined) {
  if (!decoded || typeof decoded !== "object" || !decoded.meta) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "projection",
      "nil_decoded_meta",
      "decoded LedgerCloseMeta must not be null",
      "failed",
    );
  }

  const { outerVariant, meta } = decoded;
  if (outerVariant !== 0 && outerVariant !== 1 && outerVariant !== 2) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "unsupported_lcm_variant",
      `unsupported LedgerCloseMeta outer variant V=${String(outerVariant)}`,
      "failed",
    );
  }

  // Bounded pre-check: count envelopes directly from XDR structures before any
  // operation-summary traversal, envelope classification, or operation counting.
  const envelopeCount = countTxSetEnvelopesBounded(
    outerVariant,
    meta,
    MAX_PROJECTED_OPERATION_TXS,
  );
  if (envelopeCount > MAX_PROJECTED_OPERATION_TXS) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "projection",
      "projection_limit_exceeded",
      `tx_set envelope count ${envelopeCount} exceeds MaxProjectedOperationTxs (${MAX_PROJECTED_OPERATION_TXS})`,
      "succeeded",
    );
  }

  const ledger = extractLedgerHeaderProjection(meta);
  const txSetSummary = buildTxSetSummary(outerVariant, meta, envelopeCount, observers);
  const txProcessing = buildTxProcessingEntries(meta, observers);

  const projection = {
    projection_version: OPERATION_PROJECTION_VERSION,
    xdr_type: "LedgerCloseMeta",
    outer_variant: outerVariant,
    ledger,
    tx_set_summary: txSetSummary,
    tx_processing: txProcessing,
  };

  const maxBytes = observers?.maxBytes ?? MAX_OPERATION_PROJECTION_BYTES;
  const encoded = canonicalOperationProjectionJSON(projection);
  const byteLen = Buffer.byteLength(encoded, "utf8");
  if (byteLen > maxBytes) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "projection",
      "projection_limit_exceeded",
      `ops-1 projection size ${byteLen} bytes exceeds MaxOperationProjectionBytes (${maxBytes})`,
      "invalid_input",
    );
  }

  return projection;
}

export function canonicalOperationProjectionJSON(projection) {
  return JSON.stringify(projection);
}

function extractLedgerHeaderProjection(meta) {
  const headerEntry = meta.ledgerHeader;
  const header = headerEntry?.header;
  const scpValue = header?.scpValue;
  if (!headerEntry || !header || !scpValue) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "invalid_ledger_header",
      "LedgerCloseMeta has missing ledgerHeader",
      "failed",
    );
  }

  if (!Number.isInteger(header.ledgerSeq) || header.ledgerSeq < 0) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "invalid_ledger_seq",
      "ledger.sequence must be a non-negative integer",
      "invalid_input",
    );
  }
  if (!Number.isInteger(header.ledgerVersion) || header.ledgerVersion < 0) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "invalid_protocol_version",
      "ledger.protocol_version must be a non-negative integer",
      "invalid_input",
    );
  }

  return {
    sequence: header.ledgerSeq,
    protocol_version: header.ledgerVersion,
    close_time_unix: safeBigIntToNumber(scpValue.closeTime, "ledger.close_time_unix"),
    ledger_hash: bytesValueToLowerHex(headerEntry.hash, "ledger.ledger_hash"),
    previous_ledger_hash: bytesValueToLowerHex(
      header.previousLedgerHash,
      "ledger.previous_ledger_hash",
    ),
  };
}

function countTxSetEnvelopesBounded(outerVariant, meta, maxTxs) {
  if (outerVariant === 0) {
    const txs = meta?.txSet?.txs;
    return Array.isArray(txs) ? txs.length : 0;
  }
  const ts = meta?.txSet;
  if (!ts || ts.type !== "v1TxSet" || !ts.v1TxSet) {
    return 0;
  }
  let count = 0;
  const phases = ts.v1TxSet.phases ?? [];
  for (const ph of phases) {
    if (ph.type === "v0Components") {
      for (const comp of ph.v0Components ?? []) {
        const txs = comp?.txsMaybeDiscountedFee?.txs;
        if (Array.isArray(txs)) {
          count += txs.length;
          if (count > maxTxs) {
            return count;
          }
        }
      }
    } else if (ph.type === "parallelTxsComponent") {
      const stages = ph.parallelTxsComponent?.executionStages ?? [];
      for (const stage of stages) {
        for (const cluster of stage) {
          if (Array.isArray(cluster)) {
            count += cluster.length;
            if (count > maxTxs) {
              return count;
            }
          }
        }
      }
    }
  }
  return count;
}

function forEachTxSetEnvelope(outerVariant, meta, fn) {
  if (outerVariant === 0) {
    const txs = meta?.txSet?.txs ?? [];
    for (const env of txs) {
      fn(env);
    }
    return;
  }
  const ts = meta?.txSet;
  if (!ts || ts.type !== "v1TxSet" || !ts.v1TxSet) {
    return;
  }
  for (const ph of ts.v1TxSet.phases ?? []) {
    if (ph.type === "v0Components") {
      for (const comp of ph.v0Components ?? []) {
        const txs = comp?.txsMaybeDiscountedFee?.txs;
        if (Array.isArray(txs)) {
          for (const env of txs) {
            fn(env);
          }
        }
      }
    } else if (ph.type === "parallelTxsComponent") {
      const stages = ph.parallelTxsComponent?.executionStages ?? [];
      for (const stage of stages) {
        for (const cluster of stage) {
          if (Array.isArray(cluster)) {
            for (const env of cluster) {
              fn(env);
            }
          }
        }
      }
    }
  }
}

function buildTxSetSummary(outerVariant, meta, envelopeCount, observers) {
  if (observers?.onSummaryStart) {
    observers.onSummaryStart();
  }

  const envelopeTypeCounts = {
    tx_v0: 0,
    tx: 0,
    fee_bump: 0,
  };
  const opTypeCounts = Object.create(null);
  let muxedSourceCount = 0;

  const accumulateOps = (ops) => {
    for (const op of ops ?? []) {
      if (op?.sourceAccount?.type === "keyTypeMuxedEd25519") {
        muxedSourceCount += 1;
      }
      const opTypeName = mapOperationType(op?.body?.type);
      opTypeCounts[opTypeName] = (opTypeCounts[opTypeName] ?? 0) + 1;
    }
  };

  forEachTxSetEnvelope(outerVariant, meta, (env) => {
    if (!env || typeof env !== "object") {
      throw new AdapterError(
        EXIT_DECODE_ERROR,
        "decode",
        "invalid_envelope",
        "TransactionEnvelope must be an object",
        "failed",
      );
    }
    switch (env.type) {
      case "envelopeTypeTxV0": {
        const v0 = env.v0;
        if (!v0?.tx) {
          throw new AdapterError(
            EXIT_DECODE_ERROR,
            "decode",
            "nil_tx_v0_envelope",
            "EnvelopeTypeTxV0 has missing v0 payload",
            "failed",
          );
        }
        envelopeTypeCounts.tx_v0 += 1;
        accumulateOps(v0.tx.operations);
        break;
      }
      case "envelopeTypeTx": {
        const v1 = env.v1;
        if (!v1?.tx) {
          throw new AdapterError(
            EXIT_DECODE_ERROR,
            "decode",
            "nil_tx_v1_envelope",
            "EnvelopeTypeTx has missing v1 payload",
            "failed",
          );
        }
        envelopeTypeCounts.tx += 1;
        if (v1.tx.sourceAccount?.type === "keyTypeMuxedEd25519") {
          muxedSourceCount += 1;
        }
        accumulateOps(v1.tx.operations);
        break;
      }
      case "envelopeTypeTxFeeBump": {
        const feeBump = env.feeBump;
        if (!feeBump?.tx) {
          throw new AdapterError(
            EXIT_DECODE_ERROR,
            "decode",
            "nil_fee_bump_envelope",
            "EnvelopeTypeTxFeeBump has missing feeBump payload",
            "failed",
          );
        }
        envelopeTypeCounts.fee_bump += 1;
        if (feeBump.tx.feeSource?.type === "keyTypeMuxedEd25519") {
          muxedSourceCount += 1;
        }
        const inner = feeBump.tx.innerTx;
        if (!inner || inner.type !== "envelopeTypeTx" || !inner.v1?.tx) {
          throw new AdapterError(
            EXIT_DECODE_ERROR,
            "decode",
            "invalid_fee_bump_inner_tx",
            `fee-bump inner tx has invalid type "${String(inner?.type)}" or missing v1 payload`,
            "failed",
          );
        }
        if (inner.v1.tx.sourceAccount?.type === "keyTypeMuxedEd25519") {
          muxedSourceCount += 1;
        }
        accumulateOps(inner.v1.tx.operations);
        break;
      }
      default:
        throw new AdapterError(
          EXIT_DECODE_ERROR,
          "decode",
          "unknown_envelope_type",
          `unknown TransactionEnvelope type "${String(env.type)}"`,
          "failed",
        );
    }
  });

  const sortedOpTypeCounts = {};
  for (const key of Object.keys(opTypeCounts).sort()) {
    sortedOpTypeCounts[key] = opTypeCounts[key];
  }

  return {
    envelope_count: envelopeCount,
    envelope_type_counts: envelopeTypeCounts,
    muxed_source_count: muxedSourceCount,
    op_type_counts: sortedOpTypeCounts,
  };
}

function buildTxProcessingEntries(meta, observers) {
  const procs = meta?.txProcessing;
  if (!Array.isArray(procs)) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "invalid_tx_processing",
      "LedgerCloseMeta has missing txProcessing array",
      "failed",
    );
  }
  if (procs.length > MAX_PROJECTED_OPERATION_TXS) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "projection",
      "projection_limit_exceeded",
      `tx_processing length ${procs.length} exceeds MaxProjectedOperationTxs (${MAX_PROJECTED_OPERATION_TXS})`,
      "succeeded",
    );
  }

  if (observers?.onTxProcessingStart) {
    observers.onTxProcessingStart();
  }

  // Pass 1 (bounded preflight): validate entries, identify applicable operation-result
  // arrays, and enforce MaxProjectedOperationsTotal before mapping result codes or
  // constructing projected entries.
  const inspectedItems = [];
  let totalOps = 0;

  for (let i = 0; i < procs.length; i++) {
    const inspected = inspectTxProcessingItem(i, procs[i]);
    totalOps += inspected.opResults.length;
    if (totalOps > MAX_PROJECTED_OPERATIONS_TOTAL) {
      throw new AdapterError(
        EXIT_DECODE_ERROR,
        "projection",
        "projection_limit_exceeded",
        `total op_result_codes count ${totalOps} exceeds MaxProjectedOperationsTotal (${MAX_PROJECTED_OPERATIONS_TOTAL})`,
        "succeeded",
      );
    }
    inspectedItems.push(inspected);
  }

  if (observers?.onTxResultMappingStart) {
    observers.onTxResultMappingStart();
  }

  // Pass 2 (projection): construct projected entries and map operation-result codes
  // only after the cumulative operation-result preflight has succeeded.
  const entries = [];
  for (let i = 0; i < inspectedItems.length; i++) {
    entries.push(projectInspectedTxProcessingItem(i, inspectedItems[i]));
  }

  return entries;
}

function inspectTxProcessingItem(idx, item) {
  const resPair = item?.result;
  const txMeta = item?.txApplyProcessing;
  const outerRes = resPair?.result?.result;
  if (!resPair || !outerRes || !txMeta) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "invalid_tx_processing_item",
      `tx_processing[${idx}] has missing result or txApplyProcessing`,
      "failed",
    );
  }

  const outerCode = outerRes.type;
  const outerCodeStr = mapTransactionResultCode(outerCode);

  let hasInner = false;
  let innerCodeStr = null;
  let opResults = [];

  if (
    outerCode === "txFeeBumpInnerSuccess" ||
    outerCode === "txFeeBumpInnerFailed"
  ) {
    const innerPair = outerRes.innerResultPair;
    const innerRes = innerPair?.result?.result;
    if (!innerPair || !innerRes) {
      throw new AdapterError(
        EXIT_DECODE_ERROR,
        "decode",
        "nil_inner_result_pair",
        `tx_processing[${idx}]: ${outerCodeStr} has missing innerResultPair`,
        "failed",
      );
    }
    hasInner = true;
    innerCodeStr = mapTransactionResultCode(innerRes.type);
    if (Array.isArray(innerRes.results)) {
      opResults = innerRes.results;
    }
  } else if (outerCode === "txSuccess" || outerCode === "txFailed") {
    if (Array.isArray(outerRes.results)) {
      opResults = outerRes.results;
    }
  }

  return {
    resPair,
    txMeta,
    outerCodeStr,
    hasInner,
    innerCodeStr,
    opResults,
  };
}

function projectInspectedTxProcessingItem(idx, inspected) {
  const { resPair, txMeta, outerCodeStr, hasInner, innerCodeStr, opResults } =
    inspected;

  const opResultCodes = [];
  for (let j = 0; j < opResults.length; j++) {
    opResultCodes.push(formatOperationResultEntry(opResults[j]));
  }

  const { txMetaVersion, opMetaCount } = extractTxMetaVersionAndCount(idx, txMeta);

  return {
    tx_hash: bytesValueToLowerHex(
      resPair.transactionHash,
      `tx_processing[${idx}].tx_hash`,
    ),
    tx_result_code: outerCodeStr,
    has_inner_result: hasInner,
    inner_tx_result_code: innerCodeStr,
    tx_meta_version: txMetaVersion,
    op_meta_count: opMetaCount,
    op_result_codes: opResultCodes,
  };
}

function extractTxMetaVersionAndCount(idx, txMeta) {
  switch (txMeta.type) {
    case "operations":
      if (!Array.isArray(txMeta.operations)) {
        throw new AdapterError(
          EXIT_DECODE_ERROR,
          "decode",
          "invalid_tx_meta",
          `tx_processing[${idx}]: TransactionMeta V0 has missing operations`,
          "failed",
        );
      }
      return { txMetaVersion: 0, opMetaCount: txMeta.operations.length };
    case "v1":
      if (!Array.isArray(txMeta.v1?.operations)) {
        throw new AdapterError(
          EXIT_DECODE_ERROR,
          "decode",
          "invalid_tx_meta",
          `tx_processing[${idx}]: TransactionMeta V1 has missing v1.operations`,
          "failed",
        );
      }
      return { txMetaVersion: 1, opMetaCount: txMeta.v1.operations.length };
    case "v2":
      if (!Array.isArray(txMeta.v2?.operations)) {
        throw new AdapterError(
          EXIT_DECODE_ERROR,
          "decode",
          "invalid_tx_meta",
          `tx_processing[${idx}]: TransactionMeta V2 has missing v2.operations`,
          "failed",
        );
      }
      return { txMetaVersion: 2, opMetaCount: txMeta.v2.operations.length };
    case "v3":
      if (!Array.isArray(txMeta.v3?.operations)) {
        throw new AdapterError(
          EXIT_DECODE_ERROR,
          "decode",
          "invalid_tx_meta",
          `tx_processing[${idx}]: TransactionMeta V3 has missing v3.operations`,
          "failed",
        );
      }
      return { txMetaVersion: 3, opMetaCount: txMeta.v3.operations.length };
    case "v4":
      if (!Array.isArray(txMeta.v4?.operations)) {
        throw new AdapterError(
          EXIT_DECODE_ERROR,
          "decode",
          "invalid_tx_meta",
          `tx_processing[${idx}]: TransactionMeta V4 has missing v4.operations`,
          "failed",
        );
      }
      return { txMetaVersion: 4, opMetaCount: txMeta.v4.operations.length };
    default:
      throw new AdapterError(
        EXIT_DECODE_ERROR,
        "decode",
        "invalid_tx_meta",
        `tx_processing[${idx}]: unsupported TransactionMeta type "${String(txMeta.type)}"`,
        "failed",
      );
  }
}
