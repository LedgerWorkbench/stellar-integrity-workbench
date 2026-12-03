import {
  ADAPTER_ID,
  ADAPTER_VERSION,
  AdapterError,
  EXIT_INTERNAL_ERROR,
  EXIT_OK,
  EXIT_PROTOCOL_ERROR,
  EXIT_USAGE_ERROR,
  PROTOCOL_VERSION,
  SDK_VERSION,
  SUPPORTED_INPUT_FORMAT,
  loadAndVerifyInput,
  parseAndValidateRequest,
  readBoundedStdin,
} from "./protocol.js";
import { decodeLedgerCloseMeta } from "./decoder.js";
import { buildSemanticProjection } from "./projection.js";
import { buildOperationProjection } from "./op_projection.js";
import { SUPPORTED_OPERATION_OPS } from "./protocol.js";

function logStderr(level, msg, fields = {}) {
  process.stderr.write(
    JSON.stringify({ level, msg, adapter_id: ADAPTER_ID, ...fields }) + "\n",
  );
}

function printUsage() {
  process.stderr.write(
    `Usage: node src/index.js [command]\n\n` +
      `When invoked without arguments, reads one Protocol v1 JSON request from stdin\n` +
      `and writes one JSON result to stdout.\n\n` +
      `Commands:\n` +
      `  version   Print the adapter version\n` +
      `  help      Show this help message\n`,
  );
}

async function main() {
  const args = process.argv.slice(2);
  if (args.length === 1) {
    if (args[0] === "version") {
      process.stdout.write(`${ADAPTER_ID}-adapter ${ADAPTER_VERSION} (protocol ${PROTOCOL_VERSION}, sdk ${SDK_VERSION})\n`);
      return EXIT_OK;
    }
    if (args[0] === "help" || args[0] === "-h" || args[0] === "--help") {
      printUsage();
      return EXIT_OK;
    }
  }
  if (args.length > 0) {
    logStderr("error", "unexpected CLI arguments");
    printUsage();
    return EXIT_USAGE_ERROR;
  }

  const startMs = Date.now();
  let req;
  try {
    const rawStdin = await readBoundedStdin();
    req = parseAndValidateRequest(rawStdin);
  } catch (err) {
    if (err instanceof AdapterError) {
      logStderr("error", err.message, { code: err.code });
      return err.exitCode;
    }
    logStderr("error", "unexpected protocol error");
    return EXIT_PROTOCOL_ERROR;
  }

  try {
    const { data, sha256 } = loadAndVerifyInput(
      req.input_path,
      req.limits.max_input_bytes,
      req.input_sha256,
    );
    const decoded = decodeLedgerCloseMeta(data);
    const projection =
      req.operation === SUPPORTED_OPERATION_OPS
        ? buildOperationProjection(decoded)
        : buildSemanticProjection(decoded);

    const result = {
      schema_version: PROTOCOL_VERSION,
      run_id: req.run_id,
      case_id: req.case_id,
      adapter_id: ADAPTER_ID,
      adapter_version: ADAPTER_VERSION,
      sdk_version: SDK_VERSION,
      execution: {
        status: "completed",
        exit_code: EXIT_OK,
        duration_ms: Math.max(0, Date.now() - startMs),
      },
      input: {
        sha256,
      },
      decode: {
        status: "success",
        detected_type: SUPPORTED_INPUT_FORMAT,
      },
      semantic_projection: projection,
      diagnostics: [],
      capabilities_used: [req.operation],
    };

    process.stdout.write(JSON.stringify(result) + "\n");
    return EXIT_OK;
  } catch (err) {
    const exitCode = err instanceof AdapterError ? err.exitCode : EXIT_INTERNAL_ERROR;
    const stage = err instanceof AdapterError ? err.stage : "internal";
    const code = err instanceof AdapterError ? err.code : "internal_error";
    const decodeStatus = err instanceof AdapterError ? err.decodeStatus : "not_attempted";
    const message = err instanceof AdapterError ? err.message : "unexpected adapter internal failure";

    const result = {
      schema_version: PROTOCOL_VERSION,
      run_id: req.run_id,
      case_id: req.case_id,
      adapter_id: ADAPTER_ID,
      adapter_version: ADAPTER_VERSION,
      sdk_version: SDK_VERSION,
      execution: {
        status: "failed",
        exit_code: exitCode,
        duration_ms: Math.max(0, Date.now() - startMs),
      },
      input: {
        sha256: req.input_sha256,
      },
      decode: {
        status: decodeStatus,
        detected_type: null,
      },
      semantic_projection: null,
      diagnostics: [{ stage, code, message }],
      capabilities_used: [],
    };

    logStderr("error", message, { stage, code, run_id: req.run_id });
    process.stdout.write(JSON.stringify(result) + "\n");
    return exitCode;
  }
}

const code = await main();
process.exit(code);
