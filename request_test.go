package main

import (
	"bytes"
	"testing"
)

func TestParseRequestPositive(t *testing.T) {
	raw := []byte(
		"POST /submit HTTP/1.1\r\n" +
			"Host: localhost:8080\r\n" +
			"User-Agent: GoClient/1.0\r\n" +
			"Accept-Encoding: gzip\r\n" +
			"Cookie: session_id=abc123\r\n" +
			"Content-Length: 11\r\n" +
			"\r\n" +
			"hello world",
	)
	req,err := parseRequest(raw)
	if err != nil{
		t.Fatalf("unexpected error: %v", err)
	}
	if req.Method != "POST" {
		t.Errorf("Expected Method to be POST, but got %s", req.Method)
	}
	if req.FileName != "/submit" {
		t.Errorf("Expected FileName to be /submit, but got %s", req.FileName)
	}	
	if req.HTTPVersion != "HTTP/1.1" {
		t.Errorf("Expected HTTPVersion to be HTTP/1.1, but got %s", req.HTTPVersion)
	}
	if req.Host != "localhost:8080" {
		t.Errorf("Expected Host to be localhost:8080, but got %s", req.Host)
	}
	if req.UserAgent != "GoClient/1.0" {
		t.Errorf("Expected UserAgent to be GoClient/1.0, but got %s", req.UserAgent)
	}
	if req.AcceptEncoding != "gzip" {
		t.Errorf("Expected AcceptEncoding to be gzip, but got %s", req.AcceptEncoding)
	}
	if req.Cookie != "session_id=abc123" {
		t.Errorf("Expected Cookie to be session_id=abc123, but got %s", req.Cookie)
	}
	if req.ContentLength != 11 {
		t.Errorf("Expected ContentLength to be 11, but got %d", req.ContentLength)
	}
	if !bytes.Equal(req.Body, []byte("hello world")) {
		t.Errorf("Expected Body to be 'hello world', but got %s", req.Body)
	}
}

func TestParseRequestNegative(t *testing.T) {
	tests := []struct {
		name string
		raw  []byte
	}{
		{
			name: "empty request bytes",
			raw:  []byte(""),
		},
		{
			name: "missing header-body separator",
			raw:  []byte("GET /index.html HTTP/1.1\r\nHost: localhost:8080"),
		},
		{
			name: "blank request line",
			raw:  []byte("   \r\nHost: localhost:8080\r\n\r\n"),
		},
		{
			name: "request line missing version",
			raw:  []byte("GET /index.html\r\n\r\n"),
		},
		{
			name: "request line with extra field",
			raw:  []byte("GET /index.html HTTP/1.1 EXTRA\r\n\r\n"),
		},
		{
			name: "header missing colon",
			raw:  []byte("GET /index.html HTTP/1.1\r\nInvalidHeader\r\n\r\n"),
		},
		{
			name: "empty header key",
			raw:  []byte("GET /index.html HTTP/1.1\r\n: some-value\r\n\r\n"),
		},
		{
			name: "empty header value",
			raw:  []byte("GET /index.html HTTP/1.1\r\nHost:   \r\n\r\n"),
		},
		{
			name: "non-numeric Content-Length",
			raw:  []byte("POST /submit HTTP/1.1\r\nContent-Length: abc\r\n\r\nhello"),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parseRequest(tc.raw)
			if err == nil {
				t.Errorf("case %q: expected an error, got nil", tc.name)
			}
		})
	}
}