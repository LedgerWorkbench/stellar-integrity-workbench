package reportsafety_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/LedgerWorkbench/stellar-integrity-workbench/internal/reportsafety"
)

func TestValidateJSON_RejectsSensitiveContentAndFailsClosed(t *testing.T) {
	fakeSeed := "S" + strings.Repeat("B", 55)

	tests := []struct {
		name   string
		secret string
		json   string
	}{
		{"unix_path", "/home/alice/key.txt", `{"notes":"loaded from /home/alice/key.txt"}`},
		{"windows_path", `C:\Users\bob\secret`, `{"notes":"C:\\Users\\bob\\secret"}`},
		{"unc_path", `\\server\share\file`, `{"notes":"\\\\server\\share\\file"}`},
		{"file_uri", "file:///etc/shadow", `{"notes":"file:///etc/shadow"}`},
		{"bearer", "Bearer tok_abcdef123456", `{"msg":"Bearer tok_abcdef123456"}`},
		{"cred_assign", "secret_val_9999", `{"msg":"api_key=secret_val_9999"}`},
		{"pem", "-----BEGIN EC PRIVATE KEY-----", `{"msg":"-----BEGIN EC PRIVATE KEY-----"}`},
		{"stellar_seed", fakeSeed, `{"seed":"` + fakeSeed + `"}`},
		{"url_userinfo", "hunter2", `{"url":"https://user:hunter2@example.invalid/x"}`},
		{"url_query_camelCase", "tok_val_123", `{"url":"https://example.invalid/x?accessToken=tok_val_123"}`},
		{"prop_snake_case", "opaque-1", `{"api_key":"opaque-1"}`},
		{"prop_kebab_case", "opaque-2", `{"client-secret":"opaque-2"}`},
		{"prop_camelCase", "opaque-3", `{"secretAccessKey":"opaque-3"}`},
		{"nested_array", "opaque-4", `{"items":[{"sessionToken":"opaque-4"}]}`},
		{"malformed_json", "{not-json", `{not-json`},
		{"trailing_json", "extra", `{"ok":"yes"}{"extra":true}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := reportsafety.ValidateJSON([]byte(tc.json))
			if !errors.Is(err, reportsafety.ErrUnsafeReportContent) {
				t.Fatalf("got err=%v, want ErrUnsafeReportContent", err)
			}
			if tc.secret != "" && strings.Contains(err.Error(), tc.secret) {
				t.Errorf("error leaked secret %q: %v", tc.secret, err)
			}
		})
	}
}

func TestValidateJSON_AllowsSafePublicURLAndRelativePath(t *testing.T) {
	safe := `{"url":"https://aws-public-blockchain.s3.amazonaws.com/v1.1/stellar/ledgers/pubnet/sample.xdr.zst","object_path":"pubnet/ledgers/100.xdr","api_key":""}`
	if err := reportsafety.ValidateJSON([]byte(safe)); err != nil {
		t.Fatalf("expected safe JSON to pass, got: %v", err)
	}
}

func TestValidateValue_NilAndUnserializable(t *testing.T) {
	if err := reportsafety.ValidateValue(nil); err != nil {
		t.Fatalf("ValidateValue(nil) = %v, want nil", err)
	}
	err := reportsafety.ValidateValue(func() {})
	if !errors.Is(err, reportsafety.ErrUnsafeReportContent) {
		t.Fatalf("ValidateValue(func) = %v, want ErrUnsafeReportContent", err)
	}
}
