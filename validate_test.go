package main

import (
	"errors"
	"net/http"
	"testing"
)

func TestValidateRequestPositive(t *testing.T) {
	cfg := defaultConfig()

	req := request{
		Method:        "POST",
		FileName:      "/api/items",
		HTTPVersion:   "HTTP/1.1",
		Headers:       map[string]string{"Content-Type": "application/json; charset=utf-8"},
		ContentLength: 11,
		Body:          []byte(`{"ok":true}`),
	}

	if err := validateRequest(req, cfg); err != nil {
		t.Fatalf("expected valid request to pass (nil error), got: %v", err)
	}
}

func TestValidateRequestNegative(t *testing.T) {
	baseCfg := defaultConfig()

	baseReq := func() request {
		return request{
			Method:        "POST",
			FileName:      "/api/items",
			HTTPVersion:   "HTTP/1.1",
			Headers:       map[string]string{"Content-Type": "application/json"},
			ContentLength: 2,
			Body:          []byte("{}"),
		}
	}

	tests := []struct {
		name           string
		expectedStatus int
		mutate         func(req *request, cfg *Config)
	}{
		{
			name:           "missing_method",
			expectedStatus: http.StatusBadRequest,
			mutate: func(req *request, cfg *Config) {
				req.Method = ""
			},
		},
		{
			name:           "disallowed_method",
			expectedStatus: http.StatusMethodNotAllowed,
			mutate: func(req *request, cfg *Config) {
				req.Method = "TRACE"
			},
		},
		{
			name:           "unsupported_http_version",
			expectedStatus: http.StatusHTTPVersionNotSupported,
			mutate: func(req *request, cfg *Config) {
				req.HTTPVersion = "HTTP/2.0"
			},
		},
		{
			name:           "missing_leading_slash",
			expectedStatus: http.StatusBadRequest,
			mutate: func(req *request, cfg *Config) {
				req.FileName = "api/items"
			},
		},
		{
			name:           "uri_exceeds_max_length",
			expectedStatus: http.StatusRequestURITooLong,
			mutate: func(req *request, cfg *Config) {
				cfg.MaxUriLength = 5
				req.FileName = "/too-long-path"
			},
		},
		{
			name:           "content_length_exceeds_max_payload",
			expectedStatus: http.StatusRequestEntityTooLarge,
			mutate: func(req *request, cfg *Config) {
				cfg.MaxPayload = 10
				req.ContentLength = 11
				req.Body = []byte("12345678901")
			},
		},
		{
			name:           "body_length_mismatch",
			expectedStatus: http.StatusBadRequest,
			mutate: func(req *request, cfg *Config) {
				req.ContentLength = 10
				req.Body = []byte("short")
			},
		},
		{
			name:           "unsupported_media_type",
			expectedStatus: http.StatusUnsupportedMediaType,
			mutate: func(req *request, cfg *Config) {
				req.Headers["Content-Type"] = "application/xml"
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := baseReq()
			cfg := baseCfg
			tc.mutate(&req, &cfg)

			err := validateRequest(req, cfg)
			if err == nil {
				t.Fatalf("expected error with status %d for %q, got nil", tc.expectedStatus, tc.name)
			}

			var vErr validationError
			if !errors.As(err, &vErr) {
				t.Fatalf("expected validationError for %q, got %T (%v)", tc.name, err, err)
			}

			if vErr.StatusCode != tc.expectedStatus {
				t.Errorf("expected status %d for %q, got %d (%s)", tc.expectedStatus, tc.name, vErr.StatusCode, vErr.Message)
			}
		})
	}
}
