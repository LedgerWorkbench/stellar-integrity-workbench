import { xdr } from "@stellar/stellar-sdk";
import { AdapterError, EXIT_DECODE_ERROR } from "./protocol.js";

/**
 * Decodes raw binary LedgerCloseMeta XDR bytes using @stellar/stellar-sdk@17.4.0.
 *
 * Pre-checks the 4-byte outer union discriminant so unsupported outer variants
 * are classified explicitly as decode.status = "unsupported_type" rather than
 * generic malformed XDR, and validates internal transaction-set / processing
 * structure before returning.
 */
export function decodeLedgerCloseMeta(rawBytes) {
  if (!Buffer.isBuffer(rawBytes) && !(rawBytes instanceof Uint8Array)) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "invalid_input_buffer",
      "input payload must be raw bytes",
      "invalid_input",
    );
  }

  const buf = Buffer.isBuffer(rawBytes) ? rawBytes : Buffer.from(rawBytes);
  if (buf.length < 4) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "xdr_truncated_discriminant",
      `LedgerCloseMeta XDR too short (${buf.length} bytes)`,
      "invalid_input",
    );
  }

  const outerVariant = buf.readInt32BE(0);
  if (outerVariant !== 0 && outerVariant !== 1 && outerVariant !== 2) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "unsupported_outer_variant",
      `unsupported LedgerCloseMeta outer variant ${outerVariant} (supported: 0, 1, 2)`,
      "unsupported_type",
    );
  }

  let lcm;
  try {
    lcm = xdr.LedgerCloseMeta.fromXdr(new Uint8Array(buf.buffer, buf.byteOffset, buf.byteLength));
  } catch {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "xdr_unmarshal_failed",
      "failed to decode LedgerCloseMeta XDR with @stellar/stellar-sdk",
      "invalid_input",
    );
  }

  const meta = extractOuterArm(lcm, outerVariant);
  validateDecodedStructure(outerVariant, meta);

  return { outerVariant, meta };
}

function extractOuterArm(lcm, expectedVariant) {
  switch (lcm.type) {
    case "v0":
      if (expectedVariant !== 0) {
        throw new AdapterError(
          EXIT_DECODE_ERROR,
          "decode",
          "variant_mismatch",
          "decoded LedgerCloseMeta arm v0 does not match outer discriminant",
          "invalid_input",
        );
      }
      return lcm.v0;
    case "v1":
      if (expectedVariant !== 1) {
        throw new AdapterError(
          EXIT_DECODE_ERROR,
          "decode",
          "variant_mismatch",
          "decoded LedgerCloseMeta arm v1 does not match outer discriminant",
          "invalid_input",
        );
      }
      return lcm.v1;
    case "v2":
      if (expectedVariant !== 2) {
        throw new AdapterError(
          EXIT_DECODE_ERROR,
          "decode",
          "variant_mismatch",
          "decoded LedgerCloseMeta arm v2 does not match outer discriminant",
          "invalid_input",
        );
      }
      return lcm.v2;
    default:
      throw new AdapterError(
        EXIT_DECODE_ERROR,
        "decode",
        "unsupported_outer_variant",
        `unsupported LedgerCloseMeta union type ${String(lcm.type)}`,
        "unsupported_type",
      );
  }
}

function validateDecodedStructure(outerVariant, meta) {
  if (!meta || !meta.ledgerHeader || !meta.ledgerHeader.header || !meta.ledgerHeader.header.scpValue) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "missing_ledger_header",
      "decoded LedgerCloseMeta is missing ledgerHeader",
      "invalid_input",
    );
  }
  if (!Array.isArray(meta.txProcessing)) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "missing_tx_processing",
      "decoded LedgerCloseMeta is missing txProcessing array",
      "invalid_input",
    );
  }

  let txSetEnvelopeCount = 0;
  if (outerVariant === 0) {
    if (!meta.txSet || !Array.isArray(meta.txSet.txs)) {
      throw new AdapterError(
        EXIT_DECODE_ERROR,
        "decode",
        "invalid_tx_set",
        "LedgerCloseMetaV0 is missing legacy TransactionSet.txs",
        "invalid_input",
      );
    }
    txSetEnvelopeCount = meta.txSet.txs.length;
  } else {
    if (!meta.txSet || meta.txSet.type !== "v1TxSet" || !meta.txSet.v1TxSet) {
      throw new AdapterError(
        EXIT_DECODE_ERROR,
        "decode",
        "unsupported_tx_set_variant",
        `unsupported GeneralizedTransactionSet variant ${String(meta.txSet?.type)}`,
        "unsupported_type",
      );
    }
    const phases = meta.txSet.v1TxSet.phases;
    if (!Array.isArray(phases)) {
      throw new AdapterError(
        EXIT_DECODE_ERROR,
        "decode",
        "invalid_tx_set_phases",
        "TransactionSetV1 is missing phases array",
        "invalid_input",
      );
    }
    for (const phase of phases) {
      switch (phase.type) {
        case "v0Components":
          if (!Array.isArray(phase.v0Components)) {
            throw new AdapterError(
              EXIT_DECODE_ERROR,
              "decode",
              "invalid_v0_components",
              "TransactionPhase v0Components is missing",
              "invalid_input",
            );
          }
          for (const comp of phase.v0Components) {
            if (comp.type !== "txsetCompTxsMaybeDiscountedFee" || !comp.txsMaybeDiscountedFee) {
              throw new AdapterError(
                EXIT_DECODE_ERROR,
                "decode",
                "unsupported_tx_set_component",
                `unsupported TxSetComponent variant ${String(comp.type)}`,
                "unsupported_type",
              );
            }
            txSetEnvelopeCount += comp.txsMaybeDiscountedFee.txs.length;
          }
          break;
        case "parallelTxsComponent":
          if (!phase.parallelTxsComponent || !Array.isArray(phase.parallelTxsComponent.executionStages)) {
            throw new AdapterError(
              EXIT_DECODE_ERROR,
              "decode",
              "invalid_parallel_txs_component",
              "TransactionPhase parallelTxsComponent is missing executionStages",
              "invalid_input",
            );
          }
          for (const stage of phase.parallelTxsComponent.executionStages) {
            for (const cluster of stage) {
              txSetEnvelopeCount += cluster.length;
            }
          }
          break;
        default:
          throw new AdapterError(
            EXIT_DECODE_ERROR,
            "decode",
            "unsupported_transaction_phase",
            `unsupported TransactionPhase variant ${String(phase.type)}`,
            "unsupported_type",
          );
      }
    }
  }

  if (txSetEnvelopeCount !== meta.txProcessing.length) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "decode",
      "tx_count_inconsistent",
      `txSet envelope count (${txSetEnvelopeCount}) does not match txProcessing length (${meta.txProcessing.length})`,
      "invalid_input",
    );
  }
}
