import crypto from "node:crypto";
import fs from "node:fs";

export const PROTOCOL_VERSION = "1";
export const ADAPTER_ID = "js-xdr";
export const ADAPTER_VERSION = "0.1.0";
export const SDK_VERSION = "17.4.0";
export const SUPPORTED_OPERATION = "decode_ledger_meta";
export const SUPPORTED_OPERATION_OPS = "decode_ledger_operations";
export const SUPPORTED_OPERATIONS = new Set([
  SUPPORTED_OPERATION,
  SUPPORTED_OPERATION_OPS,
]);
export const SUPPORTED_INPUT_FORMAT = "LedgerCloseMeta";

export const MAX_REQUEST_BYTES = 1024 * 1024;
export const MAX_TIMEOUT_MS = 3600000;
export const MAX_LIMIT_BYTES = 1073741824;
export const MAX_ID_LENGTH = 256;
export const MAX_VERSION_LENGTH = 128;

export const EXIT_OK = 0;
export const EXIT_USAGE_ERROR = 1;
export const EXIT_INPUT_ERROR = 2;
export const EXIT_DECODE_ERROR = 3;
export const EXIT_PROTOCOL_ERROR = 4;
export const EXIT_INTERNAL_ERROR = 5;

const SHA256_RE = /^[0-9a-f]{64}$/;

const ALLOWED_TOP_KEYS = new Set([
  "schema_version",
  "run_id",
  "case_id",
  "operation",
  "input_path",
  "input_format",
  "input_sha256",
  "target",
  "limits",
]);

const ALLOWED_TARGET_KEYS = new Set([
  "adapter_id",
  "adapter_version",
  "sdk_version",
]);

const ALLOWED_LIMIT_KEYS = new Set([
  "timeout_ms",
  "max_input_bytes",
  "max_output_bytes",
]);

export class AdapterError extends Error {
  constructor(exitCode, stage, code, message, decodeStatus = "not_attempted") {
    super(message);
    this.exitCode = exitCode;
    this.stage = stage;
    this.code = code;
    this.decodeStatus = decodeStatus;
  }
}

export async function readBoundedStdin(maxBytes = MAX_REQUEST_BYTES) {
  const chunks = [];
  let total = 0;
  for await (const chunk of process.stdin) {
    const buf = Buffer.isBuffer(chunk) ? chunk : Buffer.from(chunk);
    total += buf.length;
    if (total > maxBytes) {
      throw new AdapterError(
        EXIT_PROTOCOL_ERROR,
        "protocol",
        "request_too_large",
        `request exceeds maximum allowed stdin size of ${maxBytes} bytes`,
      );
    }
    chunks.push(buf);
  }
  return Buffer.concat(chunks).toString("utf8");
}

function assertPlainObject(val, label) {
  if (val === null || typeof val !== "object" || Array.isArray(val)) {
    throw new AdapterError(
      EXIT_PROTOCOL_ERROR,
      "protocol",
      "invalid_request",
      `${label} must be a JSON object`,
    );
  }
}

function assertAllowedKeys(obj, allowed, label) {
  for (const key of Object.keys(obj)) {
    if (!allowed.has(key)) {
      throw new AdapterError(
        EXIT_PROTOCOL_ERROR,
        "protocol",
        "unknown_field",
        `unknown field "${key}" in ${label}`,
      );
    }
  }
}

function assertNonEmptyString(val, field, maxLen) {
  if (typeof val !== "string" || val.trim() === "") {
    throw new AdapterError(
      EXIT_PROTOCOL_ERROR,
      "protocol",
      "invalid_request",
      `field "${field}" must be a non-empty string`,
    );
  }
  if (maxLen !== undefined && val.length > maxLen) {
    throw new AdapterError(
      EXIT_PROTOCOL_ERROR,
      "protocol",
      "invalid_request",
      `field "${field}" exceeds maximum length ${maxLen}`,
    );
  }
}

function assertSafeIntInRange(val, field, min, max) {
  if (typeof val !== "number" || !Number.isInteger(val) || val < min || val > max) {
    throw new AdapterError(
      EXIT_PROTOCOL_ERROR,
      "protocol",
      "invalid_request",
      `field "${field}" must be an integer between ${min} and ${max}`,
    );
  }
}

export function parseAndValidateRequest(rawText) {
  if (typeof rawText !== "string" || rawText.trim() === "") {
    throw new AdapterError(
      EXIT_PROTOCOL_ERROR,
      "protocol",
      "empty_request",
      "request stdin is empty",
    );
  }

  let req;
  try {
    req = JSON.parse(rawText);
  } catch {
    throw new AdapterError(
      EXIT_PROTOCOL_ERROR,
      "protocol",
      "malformed_json",
      "request stdin is not a single valid JSON document",
    );
  }

  assertPlainObject(req, "request");
  assertAllowedKeys(req, ALLOWED_TOP_KEYS, "request");

  if (req.schema_version !== PROTOCOL_VERSION) {
    throw new AdapterError(
      EXIT_PROTOCOL_ERROR,
      "protocol",
      "unsupported_protocol_version",
      `unsupported schema_version (expected "${PROTOCOL_VERSION}")`,
    );
  }

  assertNonEmptyString(req.run_id, "run_id", MAX_ID_LENGTH);
  assertNonEmptyString(req.case_id, "case_id", MAX_ID_LENGTH);

  if (!SUPPORTED_OPERATIONS.has(req.operation)) {
    throw new AdapterError(
      EXIT_PROTOCOL_ERROR,
      "protocol",
      "unsupported_operation",
      `unsupported operation "${String(req.operation)}"`,
    );
  }

  assertNonEmptyString(req.input_path, "input_path");

  if (req.input_format !== SUPPORTED_INPUT_FORMAT) {
    throw new AdapterError(
      EXIT_PROTOCOL_ERROR,
      "protocol",
      "unsupported_input_format",
      `unsupported input_format (expected "${SUPPORTED_INPUT_FORMAT}")`,
    );
  }

  if (typeof req.input_sha256 !== "string" || !SHA256_RE.test(req.input_sha256)) {
    throw new AdapterError(
      EXIT_PROTOCOL_ERROR,
      "protocol",
      "invalid_input_sha256",
      'field "input_sha256" must be 64 lowercase hex characters',
    );
  }

  assertPlainObject(req.target, "target");
  assertAllowedKeys(req.target, ALLOWED_TARGET_KEYS, "target");
  assertNonEmptyString(req.target.adapter_id, "target.adapter_id", MAX_VERSION_LENGTH);
  assertNonEmptyString(req.target.adapter_version, "target.adapter_version", MAX_VERSION_LENGTH);
  assertNonEmptyString(req.target.sdk_version, "target.sdk_version", MAX_VERSION_LENGTH);

  if (
    req.target.adapter_id !== ADAPTER_ID ||
    req.target.adapter_version !== ADAPTER_VERSION ||
    req.target.sdk_version !== SDK_VERSION
  ) {
    throw new AdapterError(
      EXIT_PROTOCOL_ERROR,
      "protocol",
      "adapter_identity_mismatch",
      "request target does not match registered js-xdr adapter identity or SDK version",
    );
  }

  assertPlainObject(req.limits, "limits");
  assertAllowedKeys(req.limits, ALLOWED_LIMIT_KEYS, "limits");
  assertSafeIntInRange(req.limits.timeout_ms, "limits.timeout_ms", 1, MAX_TIMEOUT_MS);
  assertSafeIntInRange(req.limits.max_input_bytes, "limits.max_input_bytes", 1, MAX_LIMIT_BYTES);
  assertSafeIntInRange(req.limits.max_output_bytes, "limits.max_output_bytes", 1, MAX_LIMIT_BYTES);

  return req;
}

export function loadAndVerifyInput(inputPath, maxInputBytes, expectedSha256) {
  let lstat;
  try {
    lstat = fs.lstatSync(inputPath);
  } catch {
    throw new AdapterError(
      EXIT_INPUT_ERROR,
      "input",
      "input_open_failed",
      "staged input file cannot be accessed",
    );
  }

  if (lstat.isSymbolicLink() || !lstat.isFile()) {
    throw new AdapterError(
      EXIT_INPUT_ERROR,
      "input",
      "input_not_regular_file",
      "staged input must be a regular file",
    );
  }

  if (lstat.size > maxInputBytes) {
    throw new AdapterError(
      EXIT_INPUT_ERROR,
      "input",
      "input_too_large",
      `staged input size ${lstat.size} exceeds max_input_bytes ${maxInputBytes}`,
    );
  }

  let fd;
  let data;
  try {
    fd = fs.openSync(inputPath, fs.constants.O_RDONLY);
    const fstat = fs.fstatSync(fd);
    if (!fstat.isFile()) {
      throw new AdapterError(
        EXIT_INPUT_ERROR,
        "input",
        "input_not_regular_file",
        "staged input is not a regular file",
      );
    }
    if (fstat.size > maxInputBytes) {
      throw new AdapterError(
        EXIT_INPUT_ERROR,
        "input",
        "input_too_large",
        `staged input size ${fstat.size} exceeds max_input_bytes ${maxInputBytes}`,
      );
    }
    data = fs.readFileSync(fd);
  } catch (err) {
    if (err instanceof AdapterError) {
      throw err;
    }
    throw new AdapterError(
      EXIT_INPUT_ERROR,
      "input",
      "input_read_failed",
      "failed to read staged input file",
    );
  } finally {
    if (fd !== undefined) {
      try {
        fs.closeSync(fd);
      } catch {
        // ignore close failure on read-only descriptor
      }
    }
  }

  if (data.length > maxInputBytes) {
    throw new AdapterError(
      EXIT_INPUT_ERROR,
      "input",
      "input_too_large",
      `staged input size ${data.length} exceeds max_input_bytes ${maxInputBytes}`,
    );
  }

  const actualSha256 = crypto.createHash("sha256").update(data).digest("hex");
  if (actualSha256 !== expectedSha256) {
    throw new AdapterError(
      EXIT_INPUT_ERROR,
      "input",
      "input_sha256_mismatch",
      "staged input SHA-256 does not match request input_sha256",
    );
  }

  return { data, sha256: actualSha256 };
}
