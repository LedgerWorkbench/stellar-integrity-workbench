use serde::{Deserialize, Serialize};
use serde_json::Value;
use sha2::{Digest, Sha256};
use std::fs::{self, File};
use std::io::Read;
use std::path::Path;

pub const PROTOCOL_VERSION: &str = "1";
pub const ADAPTER_ID: &str = "rust-xdr";
pub const ADAPTER_VERSION: &str = "0.1.0";
pub const SDK_VERSION: &str = "30.0.0";
pub const SUPPORTED_OPERATION: &str = "decode_ledger_meta";
pub const SUPPORTED_OPERATION_OPS: &str = "decode_ledger_operations";
pub const SUPPORTED_INPUT_FORMAT: &str = "LedgerCloseMeta";

pub const MAX_REQUEST_BYTES: usize = 1024 * 1024;
pub const MAX_TIMEOUT_MS: u64 = 3_600_000;
pub const MAX_LIMIT_BYTES: u64 = 1_073_741_824;
pub const MAX_ID_LENGTH: usize = 256;
pub const MAX_VERSION_LENGTH: usize = 128;

pub const EXIT_OK: i32 = 0;
pub const EXIT_USAGE_ERROR: i32 = 1;
pub const EXIT_INPUT_ERROR: i32 = 2;
pub const EXIT_DECODE_ERROR: i32 = 3;
pub const EXIT_PROTOCOL_ERROR: i32 = 4;
#[allow(dead_code)]
pub const EXIT_INTERNAL_ERROR: i32 = 5;

#[derive(Debug, Clone)]
pub struct AdapterError {
    pub exit_code: i32,
    pub stage: &'static str,
    pub code: &'static str,
    pub message: String,
    pub decode_status: &'static str,
}

impl AdapterError {
    pub fn new(
        exit_code: i32,
        stage: &'static str,
        code: &'static str,
        message: impl Into<String>,
        decode_status: &'static str,
    ) -> Self {
        Self {
            exit_code,
            stage,
            code,
            message: message.into(),
            decode_status,
        }
    }
}

#[derive(Debug, Clone, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct RequestTarget {
    pub adapter_id: String,
    pub adapter_version: String,
    pub sdk_version: String,
}

#[derive(Debug, Clone, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct RequestLimits {
    pub timeout_ms: u64,
    pub max_input_bytes: u64,
    pub max_output_bytes: u64,
}

#[derive(Debug, Clone, Deserialize)]
#[serde(deny_unknown_fields)]
pub struct AdapterRequest {
    pub schema_version: String,
    pub run_id: String,
    pub case_id: String,
    pub operation: String,
    pub input_path: String,
    pub input_format: String,
    pub input_sha256: String,
    pub target: RequestTarget,
    pub limits: RequestLimits,
}

#[derive(Debug, Clone, Serialize)]
pub struct ExecutionInfo {
    pub status: String,
    pub exit_code: i32,
    pub duration_ms: u64,
}

#[derive(Debug, Clone, Serialize)]
pub struct InputInfo {
    pub sha256: String,
}

#[derive(Debug, Clone, Serialize)]
pub struct DecodeInfo {
    pub status: String,
    pub detected_type: Option<String>,
}

#[derive(Debug, Clone, Serialize)]
pub struct Diagnostic {
    pub stage: String,
    pub code: String,
    pub message: String,
}

#[derive(Debug, Clone, Serialize)]
pub struct AdapterResult {
    pub schema_version: String,
    pub run_id: String,
    pub case_id: String,
    pub adapter_id: String,
    pub adapter_version: String,
    pub sdk_version: String,
    pub execution: ExecutionInfo,
    pub input: InputInfo,
    pub decode: DecodeInfo,
    pub semantic_projection: Option<Value>,
    pub diagnostics: Vec<Diagnostic>,
    pub capabilities_used: Vec<String>,
}

pub fn read_bounded_stdin(max_bytes: usize) -> Result<String, AdapterError> {
    let mut stdin = std::io::stdin().lock();
    let mut buf = Vec::new();
    let mut limited = (&mut stdin).take((max_bytes as u64) + 1);
    limited.read_to_end(&mut buf).map_err(|e| {
        AdapterError::new(
            EXIT_PROTOCOL_ERROR,
            "protocol",
            "stdin_read_failed",
            format!("failed to read stdin request: {e}"),
            "not_attempted",
        )
    })?;
    if buf.len() > max_bytes {
        return Err(AdapterError::new(
            EXIT_PROTOCOL_ERROR,
            "protocol",
            "request_too_large",
            format!("request exceeds maximum allowed stdin size of {max_bytes} bytes"),
            "not_attempted",
        ));
    }
    String::from_utf8(buf).map_err(|_| {
        AdapterError::new(
            EXIT_PROTOCOL_ERROR,
            "protocol",
            "invalid_utf8",
            "request stdin must be valid UTF-8",
            "not_attempted",
        )
    })
}

pub fn parse_and_validate_request(raw: &str) -> Result<AdapterRequest, AdapterError> {
    let mut stream = serde_json::Deserializer::from_str(raw).into_iter::<Value>();
    let first = match stream.next() {
        Some(Ok(v)) => v,
        Some(Err(e)) => {
            return Err(AdapterError::new(
                EXIT_PROTOCOL_ERROR,
                "protocol",
                "invalid_json",
                format!("malformed request JSON: {e}"),
                "not_attempted",
            ));
        }
        None => {
            return Err(AdapterError::new(
                EXIT_PROTOCOL_ERROR,
                "protocol",
                "empty_request",
                "request stdin must contain exactly one JSON object",
                "not_attempted",
            ));
        }
    };

    if let Some(next_res) = stream.next() {
        let msg = match next_res {
            Ok(_) => "trailing JSON document is not allowed",
            Err(_) => "trailing non-whitespace bytes after JSON document",
        };
        return Err(AdapterError::new(
            EXIT_PROTOCOL_ERROR,
            "protocol",
            "trailing_json",
            msg,
            "not_attempted",
        ));
    }

    if !first.is_object() {
        return Err(AdapterError::new(
            EXIT_PROTOCOL_ERROR,
            "protocol",
            "invalid_request_type",
            "request must be a JSON object",
            "not_attempted",
        ));
    }

    let req: AdapterRequest = serde_json::from_value(first).map_err(|e| {
        AdapterError::new(
            EXIT_PROTOCOL_ERROR,
            "protocol",
            "invalid_request_schema",
            format!("request schema validation failed: {e}"),
            "not_attempted",
        )
    })?;

    validate_request_fields(&req)?;
    Ok(req)
}

fn validate_request_fields(req: &AdapterRequest) -> Result<(), AdapterError> {
    if req.schema_version != PROTOCOL_VERSION {
        return Err(AdapterError::new(
            EXIT_PROTOCOL_ERROR,
            "protocol",
            "unsupported_protocol_version",
            format!(
                "unsupported schema_version {:?} (expected {:?})",
                req.schema_version, PROTOCOL_VERSION
            ),
            "not_attempted",
        ));
    }
    if req.run_id.trim().is_empty() || req.run_id.len() > MAX_ID_LENGTH {
        return Err(AdapterError::new(
            EXIT_PROTOCOL_ERROR,
            "protocol",
            "invalid_run_id",
            "run_id must be non-empty and within length bounds",
            "not_attempted",
        ));
    }
    if req.case_id.trim().is_empty() || req.case_id.len() > MAX_ID_LENGTH {
        return Err(AdapterError::new(
            EXIT_PROTOCOL_ERROR,
            "protocol",
            "invalid_case_id",
            "case_id must be non-empty and within length bounds",
            "not_attempted",
        ));
    }
    if req.operation != SUPPORTED_OPERATION && req.operation != SUPPORTED_OPERATION_OPS {
        return Err(AdapterError::new(
            EXIT_PROTOCOL_ERROR,
            "protocol",
            "unsupported_operation",
            format!("unsupported operation {:?}", req.operation),
            "not_attempted",
        ));
    }
    if req.input_format != SUPPORTED_INPUT_FORMAT {
        return Err(AdapterError::new(
            EXIT_PROTOCOL_ERROR,
            "protocol",
            "unsupported_input_format",
            format!("unsupported input_format {:?}", req.input_format),
            "not_attempted",
        ));
    }
    if req.input_path.trim().is_empty() {
        return Err(AdapterError::new(
            EXIT_PROTOCOL_ERROR,
            "protocol",
            "invalid_input_path",
            "input_path must be non-empty",
            "not_attempted",
        ));
    }
    if !is_lower_sha256(&req.input_sha256) {
        return Err(AdapterError::new(
            EXIT_PROTOCOL_ERROR,
            "protocol",
            "invalid_input_sha256",
            "input_sha256 must be 64 lowercase hex characters",
            "not_attempted",
        ));
    }
    if req.target.adapter_id != ADAPTER_ID {
        return Err(AdapterError::new(
            EXIT_PROTOCOL_ERROR,
            "protocol",
            "adapter_id_mismatch",
            format!(
                "target.adapter_id {:?} does not match {:?}",
                req.target.adapter_id, ADAPTER_ID
            ),
            "not_attempted",
        ));
    }
    if req.target.adapter_version != ADAPTER_VERSION
        || req.target.adapter_version.len() > MAX_VERSION_LENGTH
    {
        return Err(AdapterError::new(
            EXIT_PROTOCOL_ERROR,
            "protocol",
            "adapter_version_mismatch",
            format!(
                "target.adapter_version {:?} does not match {:?}",
                req.target.adapter_version, ADAPTER_VERSION
            ),
            "not_attempted",
        ));
    }
    if req.target.sdk_version != SDK_VERSION || req.target.sdk_version.len() > MAX_VERSION_LENGTH {
        return Err(AdapterError::new(
            EXIT_PROTOCOL_ERROR,
            "protocol",
            "sdk_version_mismatch",
            format!(
                "target.sdk_version {:?} does not match {:?}",
                req.target.sdk_version, SDK_VERSION
            ),
            "not_attempted",
        ));
    }
    if req.limits.timeout_ms == 0 || req.limits.timeout_ms > MAX_TIMEOUT_MS {
        return Err(AdapterError::new(
            EXIT_PROTOCOL_ERROR,
            "protocol",
            "invalid_timeout_ms",
            "limits.timeout_ms is out of allowed bounds",
            "not_attempted",
        ));
    }
    if req.limits.max_input_bytes == 0 || req.limits.max_input_bytes > MAX_LIMIT_BYTES {
        return Err(AdapterError::new(
            EXIT_PROTOCOL_ERROR,
            "protocol",
            "invalid_max_input_bytes",
            "limits.max_input_bytes is out of allowed bounds",
            "not_attempted",
        ));
    }
    if req.limits.max_output_bytes == 0 || req.limits.max_output_bytes > MAX_LIMIT_BYTES {
        return Err(AdapterError::new(
            EXIT_PROTOCOL_ERROR,
            "protocol",
            "invalid_max_output_bytes",
            "limits.max_output_bytes is out of allowed bounds",
            "not_attempted",
        ));
    }
    Ok(())
}

pub fn load_and_verify_input(
    input_path: &str,
    expected_sha256: &str,
    max_input_bytes: u64,
) -> Result<(Vec<u8>, String), AdapterError> {
    let path = Path::new(input_path);
    let lmeta = fs::symlink_metadata(path).map_err(|e| {
        AdapterError::new(
            EXIT_INPUT_ERROR,
            "input",
            "input_stat_failed",
            format!("failed to inspect input file: {e}"),
            "not_attempted",
        )
    })?;
    if lmeta.file_type().is_symlink() {
        return Err(AdapterError::new(
            EXIT_INPUT_ERROR,
            "input",
            "input_symlink_rejected",
            "input path must not be a symbolic link",
            "not_attempted",
        ));
    }
    if !lmeta.file_type().is_file() {
        return Err(AdapterError::new(
            EXIT_INPUT_ERROR,
            "input",
            "input_not_regular_file",
            "input path must be a regular file",
            "not_attempted",
        ));
    }
    if lmeta.len() > max_input_bytes {
        return Err(AdapterError::new(
            EXIT_INPUT_ERROR,
            "input",
            "input_too_large",
            format!(
                "input size {} bytes exceeds limit of {max_input_bytes} bytes",
                lmeta.len()
            ),
            "not_attempted",
        ));
    }

    let file = File::open(path).map_err(|e| {
        AdapterError::new(
            EXIT_INPUT_ERROR,
            "input",
            "input_open_failed",
            format!("failed to open input file: {e}"),
            "not_attempted",
        )
    })?;
    let fmeta = file.metadata().map_err(|e| {
        AdapterError::new(
            EXIT_INPUT_ERROR,
            "input",
            "input_fstat_failed",
            format!("failed to stat open input file: {e}"),
            "not_attempted",
        )
    })?;
    if !fmeta.file_type().is_file() {
        return Err(AdapterError::new(
            EXIT_INPUT_ERROR,
            "input",
            "input_not_regular_file",
            "open input handle is not a regular file",
            "not_attempted",
        ));
    }
    if fmeta.len() > max_input_bytes {
        return Err(AdapterError::new(
            EXIT_INPUT_ERROR,
            "input",
            "input_too_large",
            format!(
                "input size {} bytes exceeds limit of {max_input_bytes} bytes",
                fmeta.len()
            ),
            "not_attempted",
        ));
    }

    let mut data = Vec::with_capacity(fmeta.len().min(max_input_bytes) as usize);
    let mut limited = file.take(max_input_bytes + 1);
    limited.read_to_end(&mut data).map_err(|e| {
        AdapterError::new(
            EXIT_INPUT_ERROR,
            "input",
            "input_read_failed",
            format!("failed to read input file: {e}"),
            "not_attempted",
        )
    })?;
    if (data.len() as u64) > max_input_bytes {
        return Err(AdapterError::new(
            EXIT_INPUT_ERROR,
            "input",
            "input_too_large",
            format!("input exceeds limit of {max_input_bytes} bytes"),
            "not_attempted",
        ));
    }

    let digest = hex::encode(Sha256::digest(&data));
    if digest != expected_sha256 {
        return Err(AdapterError::new(
            EXIT_INPUT_ERROR,
            "input",
            "input_sha256_mismatch",
            format!("input SHA-256 {digest} does not match expected {expected_sha256}"),
            "not_attempted",
        ));
    }

    Ok((data, digest))
}

pub fn build_success_result(
    req: &AdapterRequest,
    input_sha256: String,
    duration_ms: u64,
    projection: Value,
) -> AdapterResult {
    AdapterResult {
        schema_version: PROTOCOL_VERSION.to_string(),
        run_id: req.run_id.clone(),
        case_id: req.case_id.clone(),
        adapter_id: ADAPTER_ID.to_string(),
        adapter_version: ADAPTER_VERSION.to_string(),
        sdk_version: SDK_VERSION.to_string(),
        execution: ExecutionInfo {
            status: "completed".to_string(),
            exit_code: EXIT_OK,
            duration_ms,
        },
        input: InputInfo {
            sha256: input_sha256,
        },
        decode: DecodeInfo {
            status: "success".to_string(),
            detected_type: Some(SUPPORTED_INPUT_FORMAT.to_string()),
        },
        semantic_projection: Some(projection),
        diagnostics: Vec::new(),
        capabilities_used: vec![SUPPORTED_OPERATION.to_string()],
    }
}

pub fn build_error_result(
    req: Option<&AdapterRequest>,
    input_sha256: Option<String>,
    duration_ms: u64,
    err: &AdapterError,
) -> AdapterResult {
    let run_id = req
        .map(|r| r.run_id.clone())
        .filter(|s| !s.trim().is_empty())
        .unwrap_or_else(|| "unknown".to_string());
    let case_id = req
        .map(|r| r.case_id.clone())
        .filter(|s| !s.trim().is_empty())
        .unwrap_or_else(|| "unknown".to_string());
    let sha = input_sha256
        .or_else(|| req.map(|r| r.input_sha256.clone()))
        .filter(|s| is_lower_sha256(s))
        .unwrap_or_else(|| "0".repeat(64));

    AdapterResult {
        schema_version: PROTOCOL_VERSION.to_string(),
        run_id,
        case_id,
        adapter_id: ADAPTER_ID.to_string(),
        adapter_version: ADAPTER_VERSION.to_string(),
        sdk_version: SDK_VERSION.to_string(),
        execution: ExecutionInfo {
            status: "failed".to_string(),
            exit_code: err.exit_code,
            duration_ms,
        },
        input: InputInfo { sha256: sha },
        decode: DecodeInfo {
            status: err.decode_status.to_string(),
            detected_type: None,
        },
        semantic_projection: None,
        diagnostics: vec![Diagnostic {
            stage: err.stage.to_string(),
            code: err.code.to_string(),
            message: err.message.clone(),
        }],
        capabilities_used: Vec::new(),
    }
}

fn is_lower_sha256(s: &str) -> bool {
    s.len() == 64 && s.bytes().all(|b| matches!(b, b'0'..=b'9' | b'a'..=b'f'))
}

#[cfg(test)]
mod tests {
    use super::*;
    use std::io::Write;
    use std::time::{SystemTime, UNIX_EPOCH};

    fn valid_req_json() -> String {
        serde_json::json!({
            "schema_version": "1",
            "run_id": "run_test_01",
            "case_id": "case_test_01",
            "operation": "decode_ledger_meta",
            "input_path": "input.xdr",
            "input_format": "LedgerCloseMeta",
            "input_sha256": "a".repeat(64),
            "target": {
                "adapter_id": "rust-xdr",
                "adapter_version": "0.1.0",
                "sdk_version": "30.0.0"
            },
            "limits": {
                "timeout_ms": 10000,
                "max_input_bytes": 1024,
                "max_output_bytes": 1024
            }
        })
        .to_string()
    }

    #[test]
    fn rejects_malformed_unknown_and_trailing_json() {
        assert!(parse_and_validate_request(&valid_req_json()).is_ok());
        assert!(parse_and_validate_request("").is_err());
        assert!(parse_and_validate_request("{not json").is_err());

        let trailing_obj = format!("{}{}", valid_req_json(), valid_req_json());
        assert_eq!(
            parse_and_validate_request(&trailing_obj).unwrap_err().code,
            "trailing_json"
        );

        let trailing_junk = format!("{} }}", valid_req_json());
        assert_eq!(
            parse_and_validate_request(&trailing_junk).unwrap_err().code,
            "trailing_json"
        );

        let unknown_field =
            valid_req_json().replace("\"operation\"", "\"extra_field\":true,\"operation\"");
        assert_eq!(
            parse_and_validate_request(&unknown_field).unwrap_err().code,
            "invalid_request_schema"
        );
    }

    #[test]
    fn rejects_wrong_identity_and_bounds() {
        let wrong_id = valid_req_json().replace("\"rust-xdr\"", "\"go-ingest\"");
        assert_eq!(
            parse_and_validate_request(&wrong_id).unwrap_err().code,
            "adapter_id_mismatch"
        );

        let wrong_ver = valid_req_json().replace("\"30.0.0\"", "\"29.0.0\"");
        assert_eq!(
            parse_and_validate_request(&wrong_ver).unwrap_err().code,
            "sdk_version_mismatch"
        );
    }

    #[test]
    fn input_loader_enforces_size_and_sha256() {
        let nanos = SystemTime::now()
            .duration_since(UNIX_EPOCH)
            .unwrap()
            .as_nanos();
        let path = std::env::temp_dir().join(format!("siw_rust_proto_{nanos}.bin"));
        {
            let mut f = File::create(&path).unwrap();
            f.write_all(b"hello-xdr").unwrap();
        }
        let path_str = path.to_str().unwrap();
        let good_sha = hex::encode(Sha256::digest(b"hello-xdr"));

        let (bytes, got_sha) = load_and_verify_input(path_str, &good_sha, 100).unwrap();
        assert_eq!(bytes, b"hello-xdr");
        assert_eq!(got_sha, good_sha);

        let too_big = load_and_verify_input(path_str, &good_sha, 4).unwrap_err();
        assert_eq!(too_big.code, "input_too_large");

        let bad_sha = load_and_verify_input(path_str, &"0".repeat(64), 100).unwrap_err();
        assert_eq!(bad_sha.code, "input_sha256_mismatch");

        let _ = fs::remove_file(&path);
    }
}
