package downloader

import (
	"net/http"
	"testing"
)

func TestApplyHeaders(t *testing.T) {
	info := RequestInfo{
		Cookie:        "session=123",
		Authorization: "Bearer token",
		Referrer:      "https://example.com",
		UserAgent:     "Firefox",
		Headers: map[string]string{
			"Accept":          "application/json",
			"X-Custom":        "value",
			"Cookie":          "should-not-override",
			"Host":            "invalid.example",
			"Content-Length":  "100",
			"Accept-Encoding": "gzip",
		},
	}

	request, err := http.NewRequest(http.MethodGet, "https://example.com", nil)
	if err != nil {
		t.Fatal(err)
	}

	info.applyHeaders(request)

	tests := map[string]string{
		"Cookie":        "session=123",
		"Authorization": "Bearer token",
		"Referer":       "https://example.com",
		"User-Agent":    "Firefox",
		"Accept":        "application/json",
		"X-Custom":      "value",
	}

	for name, expected := range tests {
		if got := request.Header.Get(name); got != expected {
			t.Errorf("%s: expected %q, got %q", name, expected, got)
		}
	}

	if request.Header.Get("Host") != "" {
		t.Error("Host should not be added as a regular header")
	}

	if request.Header.Get("Content-Length") != "" {
		t.Error("Content-Length should not be added")
	}

	if request.Header.Get("Accept-Encoding") != "" {
		t.Error("Accept-Encoding should not be added")
	}
}

func TestSeparateSensitiveHeaders(t *testing.T) {
	info := RequestInfo{
		Headers: map[string]string{
			"authorization":       "Bearer token",
			"cookie":              "session=123",
			"referer":             "https://example.com",
			"user-agent":          "Firefox",
			"accept":              "application/json",
			"host":                "example.com",
			"content-length":      "100",
			"connection":          "keep-alive",
			"accept-encoding":     "gzip",
			"transfer-encoding":   "chunked",
			"proxy-authorization": "Basic token",
			"upgrade":             "websocket",
			"trailer":             "X-Checksum",
		},
	}

	info.separateSensitiveHeaders()

	tests := map[string]string{
		"authorization": info.Authorization,
		"cookie":        info.Cookie,
		"referer":       info.Referrer,
		"user-agent":    info.UserAgent,
	}

	expected := map[string]string{
		"authorization": "Bearer token",
		"cookie":        "session=123",
		"referer":       "https://example.com",
		"user-agent":    "Firefox",
	}

	for name, value := range expected {
		if tests[name] != value {
			t.Errorf("%s: expected %q, got %q", name, value, tests[name])
		}
	}

	if len(info.Headers) != 1 {
		t.Fatalf("expected only one remaining header, got %d: %+v", len(info.Headers), info.Headers)
	}

	if info.Headers["Accept"] != "application/json" {
		t.Errorf("expected Accept header to remain, got %+v", info.Headers)
	}
}

func TestSeparateSensitiveHeadersDoesNotOverrideExistingValues(t *testing.T) {
	info := RequestInfo{
		Cookie:        "existing-cookie",
		Authorization: "existing-token",
		Referrer:      "existing-referrer",
		UserAgent:     "existing-agent",
		Headers: map[string]string{
			"Cookie":        "new-cookie",
			"Authorization": "new-token",
			"Referer":       "new-referrer",
			"User-Agent":    "new-agent",
		},
	}

	info.separateSensitiveHeaders()

	if info.Cookie != "existing-cookie" ||
		info.Authorization != "existing-token" ||
		info.Referrer != "existing-referrer" ||
		info.UserAgent != "existing-agent" {
		t.Fatal("existing sensitive values were overwritten")
	}

	if len(info.Headers) != 0 {
		t.Errorf("expected sensitive headers to be removed, got %+v", info.Headers)
	}
}
