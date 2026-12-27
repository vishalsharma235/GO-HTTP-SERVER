package main

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSerializeResponseWithCookie(t *testing.T) {
	resp := newResponse(http.StatusOK)
	resp.setHeader("Content-Type", "text/plain; charset=utf-8")
	resp.setCookieIfMissing(request{}, 60)
	resp.Body = []byte("hello")

	raw := string(resp.serialize())
	if !strings.HasPrefix(raw, "HTTP/1.1 200 OK\r\n") {
		t.Fatalf("unexpected status line: %q", raw)
	}
	if !strings.Contains(raw, "Content-Length: 5\r\n") {
		t.Fatalf("missing Content-Length in response: %q", raw)
	}
	if !strings.Contains(raw, "Set-Cookie: id=") {
		t.Fatalf("expected Set-Cookie header in response: %q", raw)
	}
	if !strings.HasSuffix(raw, "\r\n\r\nhello") {
		t.Fatalf("unexpected body framing: %q", raw)
	}
}

func TestBuildErrorResponseUsesDiskPageAndFallback(t *testing.T) {
	cfg := defaultConfig()
	errDir := t.TempDir()
	pubDir := t.TempDir()
	cfg.ErrorDir = errDir
	cfg.PublicDir = pubDir

	customErr := "<h1>Custom 404 from ErrorDir</h1>"
	if err := os.WriteFile(filepath.Join(errDir, "404_NotFound.html"), []byte(customErr), 0644); err != nil {
		t.Fatalf("write error page: %v", err)
	}

	resp404 := buildErrorResponse(cfg, http.StatusNotFound, nil)
	if string(resp404.Body) != customErr {
		t.Fatalf("expected custom 404 body from ErrorDir, got %q", string(resp404.Body))
	}

	fallbackPub := "<h1>Fallback 403 from PublicDir</h1>"
	if err := os.WriteFile(filepath.Join(pubDir, "403_Forbidden.html"), []byte(fallbackPub), 0644); err != nil {
		t.Fatalf("write public fallback page: %v", err)
	}

	resp403 := buildErrorResponse(cfg, http.StatusForbidden, nil)
	if string(resp403.Body) != fallbackPub {
		t.Fatalf("expected fallback 403 body from PublicDir, got %q", string(resp403.Body))
	}

	resp415 := buildErrorResponse(cfg, http.StatusUnsupportedMediaType, nil)
	if !strings.Contains(string(resp415.Body), "415 Unsupported Media Type") {
		t.Fatalf("expected fallback 415 body, got %q", string(resp415.Body))
	}
}
