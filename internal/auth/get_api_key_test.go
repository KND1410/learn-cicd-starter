package auth

import (
	"net/http"
	"testing"
)

func TestGetAPIKey(t *testing.T) {

	headers := http.Header{}
	headers.Set("Authorization", "ApiKey abc123")

	key, err := GetAPIKey(headers)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if key != "abc123" {
		t.Errorf("expected abc123, got %s", key)
	}

	_, err = GetAPIKey(http.Header{})
	if err == nil {
		t.Error("expected error when header is missing, got nil")
	}

	headers = http.Header{}
	headers.Set("Authorization", "Bearer abc123")
	_, err = GetAPIKey(headers)
	if err == nil {
		t.Error("expected error for malformed header, got nil")
	}
}
