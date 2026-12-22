#!/usr/bin/env bash
# demo.sh — One-command Testnet cross-SDK conformance demonstration
#
# Retrieves an authentic Stellar Testnet ledger, verifies its integrity,
# and runs a three-adapter operation-level (ops-1) comparison across
# Go, JavaScript, and Rust SDK decoders.
#
# Usage:  ./demo.sh
# Prerequisites: Go 1.25+, Node.js 24+, Rust 1.87+ (stable), curl, zstd, Python 3, awk, and sha256sum or shasum

set -euo pipefail

# --- Configuration (authentic Testnet ledger 5818357) ---

LEDGER_SEQ=5818357
NETWORK="Test SDF Network ; September 2015"
PROTOCOL_VERSION=30

# AWS Public Blockchain Testnet archive (MIT-0 license)
ARCHIVE_URL="https://aws-public-blockchain.s3.amazonaws.com/v1.1/stellar/ledgers/testnet/2025-12-18/FFA81BFF--5760000-5823999/FFA7380A--5818357.xdr.zst"

# Recorded integrity metadata
COMPRESSED_SHA256="26108d1316028d42b42963f61bcfcb22f7ba8f35264e738b2ef6c332f037439f"
EXTRACTED_SIZE=350076
EXTRACTED_SHA256="beb49ed5c832db9afbf58daef37f50f7d1691a99bb9cc6cfc966913a99ddfa09"

# Verified transaction references (EXTEND_FOOTPRINT_TTL, operation type 25)
TX_HASH_1="5f20f76980a2ba2b99045ef946a118f64cc3e84f58d19a1bfec65b4109e0cd59"
TX_HASH_2="63d700d45dfc81e80dce2b666e5bf0f24f9b114e483f29f7fdabc7c141318972"

# Download size limit (32 MiB)
MAX_DOWNLOAD_BYTES=33554432

# --- Paths ---

REPO_ROOT="$(cd "$(dirname "$0")" && pwd)"
MANIFEST="$REPO_ROOT/corpus/manifests/testnet-5818357-ops1.json"
DEMO_DIR=""

# --- Helpers ---

info()  { printf '\033[1;34m==>\033[0m %s\n' "$*"; }
ok()    { printf '\033[1;32m  ✓\033[0m %s\n' "$*"; }
fail()  { printf '\033[1;31m  ✗\033[0m %s\n' "$*" >&2; exit 1; }

cleanup() {
    if [ -n "$DEMO_DIR" ] && [ -d "$DEMO_DIR" ]; then
        rm -rf "$DEMO_DIR"
    fi
}
trap cleanup EXIT

# --- Prerequisite checks ---

info "Checking prerequisites"

for cmd in go node npm cargo rustc curl zstd python3 awk; do
    command -v "$cmd" >/dev/null 2>&1 || fail "Required command not found: $cmd"
done

if ! command -v sha256sum >/dev/null 2>&1 && ! command -v shasum >/dev/null 2>&1; then
    fail "A SHA-256 utility is required (sha256sum on Linux or shasum on macOS)"
fi

sha256_file() {
    if command -v sha256sum >/dev/null 2>&1; then
        sha256sum "$1" | awk '{print $1}'
    else
        shasum -a 256 "$1" | awk '{print $1}'
    fi
}

GO_VERSION_LABEL=$(go version | awk '{print $3}')
GO_VERSION_NUMBER="${GO_VERSION_LABEL#go}"
GO_MAJOR="${GO_VERSION_NUMBER%%.*}"
GO_VERSION_REMAINDER="${GO_VERSION_NUMBER#*.}"
GO_MINOR="${GO_VERSION_REMAINDER%%.*}"
case "$GO_MAJOR:$GO_MINOR" in
    *[!0-9:]*|:*) fail "Could not parse Go version: $(go version)" ;;
esac
if [ "$GO_MAJOR" -lt 1 ] || { [ "$GO_MAJOR" -eq 1 ] && [ "$GO_MINOR" -lt 25 ]; }; then
    fail "Go 1.25+ required (found: $(go version))"
fi

NODE_VERSION_DISPLAY="$(node --version)"
NODE_VERSION_NUMBER="$NODE_VERSION_DISPLAY"
NODE_VERSION_NUMBER="${NODE_VERSION_NUMBER#v}"
NODE_MAJOR="${NODE_VERSION_NUMBER%%.*}"
case "$NODE_MAJOR" in
    ''|*[!0-9]*) fail "Could not parse Node.js version: $(node --version)" ;;
esac
[ "$NODE_MAJOR" -ge 24 ] || fail "Node.js 24+ required (found: $(node --version))"

RUST_VERSION_DISPLAY="$(rustc --version)"
RUST_VERSION_NUMBER=$(printf '%s\n' "$RUST_VERSION_DISPLAY" | awk '{print $2}')
RUST_MAJOR="${RUST_VERSION_NUMBER%%.*}"
RUST_REMAINDER="${RUST_VERSION_NUMBER#*.}"
RUST_MINOR="${RUST_REMAINDER%%.*}"
case "$RUST_MAJOR:$RUST_MINOR" in
    *[!0-9:]*|:*) fail "Could not parse Rust version: $(rustc --version)" ;;
esac
if [ "$RUST_MAJOR" -lt 1 ] || { [ "$RUST_MAJOR" -eq 1 ] && [ "$RUST_MINOR" -lt 87 ]; }; then
    fail "Rust 1.87+ required (found: $(rustc --version))"
fi

[ -f "$MANIFEST" ] || fail "Demo manifest not found: $MANIFEST"

ok "Prerequisites satisfied (Go $GO_VERSION_LABEL, Node.js $NODE_VERSION_DISPLAY, Rust $RUST_VERSION_NUMBER)"

# --- Create isolated working directory ---

DEMO_DIR=$(mktemp -d "${TMPDIR:-/tmp}/stellar-demo-XXXXXX")
chmod 0700 "$DEMO_DIR"
info "Working directory: $DEMO_DIR"

# --- Build binaries ---

info "Building workbench-worker and adapters"

mkdir -p "$REPO_ROOT/bin"
( cd "$REPO_ROOT" && go build -o ./bin/go-ingest-adapter ./cmd/go-ingest-adapter ) || fail "Go adapter build failed"
( cd "$REPO_ROOT" && go build -o ./bin/workbench-worker ./cmd/workbench-worker ) || fail "Worker build failed"
( cd "$REPO_ROOT/adapters/js-xdr-adapter" && npm ci --silent 2>/dev/null ) || fail "JS adapter install failed"
( cd "$REPO_ROOT/adapters/rust-xdr-adapter" && cargo build --release --locked --quiet 2>/dev/null ) || fail "Rust adapter build failed"
cp "$REPO_ROOT/adapters/rust-xdr-adapter/target/release/rust-xdr-adapter" "$REPO_ROOT/bin/rust-xdr-adapter" || fail "Rust adapter copy failed"

ok "All binaries built"

# --- Download authentic Testnet fixture ---

info "Downloading Testnet ledger $LEDGER_SEQ from AWS Public Blockchain"

COMPRESSED_FILE="$DEMO_DIR/$LEDGER_SEQ.xdr.zst"
curl -fsSL --max-filesize "$MAX_DOWNLOAD_BYTES" -o "$COMPRESSED_FILE" "$ARCHIVE_URL" \
    || fail "Download failed (network unavailable or source moved)"

ACTUAL_COMPRESSED_SHA256=$(sha256_file "$COMPRESSED_FILE")
[ "$ACTUAL_COMPRESSED_SHA256" = "$COMPRESSED_SHA256" ] \
    || fail "Compressed SHA-256 mismatch: expected $COMPRESSED_SHA256, got $ACTUAL_COMPRESSED_SHA256"

ok "Downloaded and verified compressed archive ($(wc -c < "$COMPRESSED_FILE") bytes)"

# --- Decompress ---

BATCH_FILE="$DEMO_DIR/$LEDGER_SEQ.xdr"
zstd -d -f "$COMPRESSED_FILE" -o "$BATCH_FILE" 2>/dev/null \
    || fail "Decompression failed"

ok "Decompressed batch file"

# --- Extract LedgerCloseMeta ---

info "Extracting LedgerCloseMeta for ledger $LEDGER_SEQ"

LCM_FILE="$DEMO_DIR/lcm_$LEDGER_SEQ.xdr"
go run "$REPO_ROOT/tools/extract-ledger-meta" \
    --input "$BATCH_FILE" \
    --ledger "$LEDGER_SEQ" \
    --output "$LCM_FILE" \
    || fail "LedgerCloseMeta extraction failed"

# --- Verify extracted file integrity ---

ACTUAL_SIZE=$(wc -c < "$LCM_FILE")
[ "$ACTUAL_SIZE" -eq "$EXTRACTED_SIZE" ] \
    || fail "Size mismatch: expected $EXTRACTED_SIZE bytes, got $ACTUAL_SIZE"

ACTUAL_SHA256=$(sha256_file "$LCM_FILE")
[ "$ACTUAL_SHA256" = "$EXTRACTED_SHA256" ] \
    || fail "SHA-256 mismatch: expected $EXTRACTED_SHA256, got $ACTUAL_SHA256"

ok "Extracted LedgerCloseMeta verified ($ACTUAL_SIZE bytes, SHA-256 matches)"

# --- Stage corpus for worker ---

CORPUS_DIR="$DEMO_DIR/corpus"
mkdir -p "$CORPUS_DIR"
cp "$LCM_FILE" "$CORPUS_DIR/lcm_$LEDGER_SEQ.xdr"

OUTPUT_DIR="$DEMO_DIR/output"
mkdir -p "$OUTPUT_DIR"

# --- Run three-adapter ops-1 comparison ---

info "Running three-adapter ops-1 cross-SDK comparison"
echo ""
echo "  Network:    $NETWORK"
echo "  Ledger:     $LEDGER_SEQ (Protocol $PROTOCOL_VERSION)"
echo "  Operation:  decode_ledger_operations (ops-1)"
echo "  Adapters:   go-ingest (v0.9.0), js-xdr (17.4.0), rust-xdr (30.0.0)"
echo "  Tx hashes:  ${TX_HASH_1:0:12}... (EXTEND_FOOTPRINT_TTL)"
echo "              ${TX_HASH_2:0:12}... (EXTEND_FOOTPRINT_TTL)"
echo ""

COMPARE_JSON="$DEMO_DIR/compare_result.json"
set +e
"$REPO_ROOT/bin/workbench-worker" compare \
    --manifest "$MANIFEST" \
    --input-root "$CORPUS_DIR" \
    --input "lcm_$LEDGER_SEQ.xdr" \
    --output-dir "$OUTPUT_DIR" \
    --operation decode_ledger_operations \
    --json > "$COMPARE_JSON" 2>/dev/null
EXIT_CODE=$?
set -e

if [ "$EXIT_CODE" -eq 4 ]; then
    fail "Comparison completed with MISMATCH (exit $EXIT_CODE) — cross-SDK discrepancy detected"
elif [ "$EXIT_CODE" -ne 0 ]; then
    cat "$COMPARE_JSON" 2>/dev/null
    fail "Comparison failed (exit $EXIT_CODE)"
fi

# --- Parse and display results ---

OUTCOME=$(python3 -c "
import json, sys
report = json.load(open(sys.argv[1]))
print(report.get('status', 'unknown'))
" "$COMPARE_JSON" 2>/dev/null || echo "unknown")

DISCREPANCIES=$(python3 -c "
import json, sys
report = json.load(open(sys.argv[1]))
print(len(report.get('discrepancies', [])))
" "$COMPARE_JSON" 2>/dev/null || echo "?")

FIELD_COMPARISONS=$(python3 -c "
import json, sys
report = json.load(open(sys.argv[1]))
print(len(report.get('field_comparisons', [])))
" "$COMPARE_JSON" 2>/dev/null || echo "?")

echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
info "RESULTS"
echo ""
echo "  Network:            $NETWORK"
echo "  Ledger sequence:    $LEDGER_SEQ"
echo "  Protocol version:   $PROTOCOL_VERSION"
echo "  Input SHA-256:      $EXTRACTED_SHA256"
echo "  Input size:         $EXTRACTED_SIZE bytes"
echo ""
echo "  Adapters compared:  go-ingest (Go SDK v0.9.0)"
echo "                      js-xdr    (@stellar/stellar-sdk 17.4.0)"
echo "                      rust-xdr  (stellar-xdr 30.0.0)"
echo ""
echo "  Comparison scope:   decode_ledger_operations (ops-1)"
echo "  Field comparisons:  $FIELD_COMPARISONS"
echo "  Discrepancies:      $DISCREPANCIES"
echo "  Outcome:            $OUTCOME"
echo ""

if [ "$OUTCOME" = "match" ]; then
    echo "  Verified Testnet transaction references:"
    echo "    $TX_HASH_1 (EXTEND_FOOTPRINT_TTL, tx_index=7)"
    echo "    $TX_HASH_2 (EXTEND_FOOTPRINT_TTL, tx_index=16)"
    echo ""
    ok "All three SDK adapters produced identical operation-level projections"
    echo ""
    echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
    exit 0
else
    fail "Unexpected comparison outcome: $OUTCOME"
fi
