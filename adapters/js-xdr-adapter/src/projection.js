import crypto from "node:crypto";
import { AdapterError, EXIT_DECODE_ERROR, SUPPORTED_INPUT_FORMAT } from "./protocol.js";

export const PROJECTION_VERSION = "1";
export const MAX_PROJECTED_TX_HASHES = 256;

const MAX_SAFE_INT_BIGINT = BigInt(Number.MAX_SAFE_INTEGER);
const MIN_SAFE_INT_BIGINT = BigInt(Number.MIN_SAFE_INTEGER);

export function bytesValueToLowerHex(bytesVal, fieldName) {
  if (!bytesVal || typeof bytesVal.toBytes !== "function") {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "projection",
      "invalid_hash_value",
      `missing BytesValue for ${fieldName}`,
      "invalid_input",
    );
  }
  const hex = Buffer.from(bytesVal.toBytes()).toString("hex").toLowerCase();
  if (!/^[0-9a-f]{64}$/.test(hex)) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "projection",
      "invalid_hash_length",
      `hash ${fieldName} is not 32 bytes`,
      "invalid_input",
    );
  }
  return hex;
}

export function safeBigIntToNumber(val, fieldName) {
  if (typeof val !== "bigint") {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "projection",
      "invalid_bigint",
      `expected bigint for ${fieldName}`,
      "invalid_input",
    );
  }
  if (val < MIN_SAFE_INT_BIGINT || val > MAX_SAFE_INT_BIGINT) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "projection",
      "integer_precision_overflow",
      `${fieldName} exceeds IEEE-754 safe integer bounds`,
      "invalid_input",
    );
  }
  return Number(val);
}

/**
 * Matches Go's github.com/stellar/go-stellar-sdk/ingest/ledger.TransactionCounts,
 * which counts TransactionResultPair.Result.Successful() (txSUCCESS and txFEE_BUMP_INNER_SUCCESS).
 */
function isTransactionResultSuccessful(txResultPair) {
  const resultType = txResultPair?.result?.result?.type;
  if (typeof resultType !== "string" || resultType === "") {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "projection",
      "missing_tx_result_code",
      "txProcessing entry is missing transaction result code",
      "invalid_input",
    );
  }
  return resultType === "txSuccess" || resultType === "txFeeBumpInnerSuccess";
}

export function buildSemanticProjection(decoded, maxHashes = MAX_PROJECTED_TX_HASHES) {
  if (!decoded || !decoded.meta) {
    throw new AdapterError(
      EXIT_DECODE_ERROR,
      "projection",
      "nil_decoded_meta",
      "decoded LedgerCloseMeta must not be null",
      "invalid_input",
    );
  }

  const { outerVariant, meta } = decoded;
  const headerEntry = meta.ledgerHeader;
  const header = headerEntry.header;

  const total = meta.txProcessing.length;
  let successful = 0;
  for (let i = 0; i < total; i++) {
    if (isTransactionResultSuccessful(meta.txProcessing[i].result)) {
      successful++;
    }
  }
  const failed = total - successful;

  const hashesTruncated = total > maxHashes;
  const limit = hashesTruncated ? maxHashes : total;
  const hashes = [];
  for (let i = 0; i < limit; i++) {
    hashes.push(
      bytesValueToLowerHex(
        meta.txProcessing[i].result.transactionHash,
        `txProcessing[${i}].result.transactionHash`,
      ),
    );
  }

  // Construct object with exact canonical property order matching Go's LedgerSemanticProjection.
  return {
    projection_version: PROJECTION_VERSION,
    xdr_type: SUPPORTED_INPUT_FORMAT,
    outer_variant: outerVariant,
    ledger: {
      sequence: header.ledgerSeq,
      protocol_version: header.ledgerVersion,
      close_time_unix: safeBigIntToNumber(header.scpValue.closeTime, "scpValue.closeTime"),
      ledger_hash: bytesValueToLowerHex(headerEntry.hash, "ledgerHeader.hash"),
      previous_ledger_hash: bytesValueToLowerHex(header.previousLedgerHash, "header.previousLedgerHash"),
    },
    transactions: {
      total,
      successful,
      failed,
      hashes,
      hashes_truncated: hashesTruncated,
    },
  };
}

export function canonicalProjectionJSON(proj) {
  const ordered = {
    projection_version: proj.projection_version,
    xdr_type: proj.xdr_type,
    outer_variant: proj.outer_variant,
    ledger: {
      sequence: proj.ledger.sequence,
      protocol_version: proj.ledger.protocol_version,
      close_time_unix: proj.ledger.close_time_unix,
      ledger_hash: proj.ledger.ledger_hash,
      previous_ledger_hash: proj.ledger.previous_ledger_hash,
    },
    transactions: {
      total: proj.transactions.total,
      successful: proj.transactions.successful,
      failed: proj.transactions.failed,
      hashes: proj.transactions.hashes,
      hashes_truncated: proj.transactions.hashes_truncated,
    },
  };
  return JSON.stringify(ordered);
}

export function canonicalProjectionHash(proj) {
  return crypto.createHash("sha256").update(canonicalProjectionJSON(proj), "utf8").digest("hex");
}
