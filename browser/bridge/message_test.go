package bridge

import (
	"encoding/json"
	"testing"
)

func TestDownloadRequestJSON(t *testing.T) {
	request := DownloadRequest{
		Type:      "download",
		URL:       "https://example.com/file.zip",
		Cookie:    "session=123",
		Referrer:  "https://example.com",
		UserAgent: "Firefox",
		Headers: map[string]string{
			"authorization": "Bearer token",
			"origin":        "https://example.com",
		},
	}

	data, err := json.Marshal(request)
	if err != nil {
		t.Fatalf("failed to marshal request: %v", err)
	}

	var decoded DownloadRequest
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal request: %v", err)
	}

	if decoded.Type != request.Type ||
		decoded.URL != request.URL ||
		decoded.Cookie != request.Cookie ||
		decoded.Referrer != request.Referrer ||
		decoded.UserAgent != request.UserAgent {
		t.Fatal("decoded request does not match original")
	}

	if decoded.Headers["authorization"] != "Bearer token" {
		t.Error("authorization header was not preserved")
	}
}

func TestResponseJSON(t *testing.T) {
	response := Response{
		Accepted:   true,
		DownloadID: 42,
	}

	data, err := json.Marshal(response)
	if err != nil {
		t.Fatalf("failed to marshal response: %v", err)
	}

	var decoded Response
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if decoded != response {
		t.Fatalf("expected %+v, got %+v", response, decoded)
	}
}

func TestResponseOmitsEmptyFields(t *testing.T) {
	data, err := json.Marshal(Response{Accepted: false})
	if err != nil {
		t.Fatalf("failed to marshal response: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}

	if _, exists := decoded["download_id"]; exists {
		t.Error("expected download_id to be omitted")
	}

	if _, exists := decoded["error"]; exists {
		t.Error("expected error to be omitted")
	}
}
