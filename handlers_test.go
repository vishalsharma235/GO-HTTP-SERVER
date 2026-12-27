package main

import (
	"encoding/base64"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

func TestHandleGetAndHead(t *testing.T) {
	cfg := defaultConfig()
	cfg.PublicDir = t.TempDir()

	filePath := filepath.Join(cfg.PublicDir, "hello.txt")
	if err := os.WriteFile(filePath, []byte("hello world"), 0644); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	getResp := handleRequest(request{
		Method:      http.MethodGet,
		FileName:    "/hello.txt",
		HTTPVersion: "HTTP/1.1",
	}, cfg)
	if getResp.StatusCode != http.StatusOK || string(getResp.Body) != "hello world" {
		t.Fatalf("unexpected GET response: status=%d body=%q", getResp.StatusCode, string(getResp.Body))
	}

	headResp := handleRequest(request{
		Method:      http.MethodHead,
		FileName:    "/hello.txt",
		HTTPVersion: "HTTP/1.1",
	}, cfg)
	if headResp.StatusCode != http.StatusOK || len(headResp.Body) != 0 {
		t.Fatalf("unexpected HEAD response: status=%d bodyLen=%d", headResp.StatusCode, len(headResp.Body))
	}
}

func TestHandlePutPostAndDeleteAuth(t *testing.T) {
	cfg := defaultConfig()
	cfg.PublicDir = t.TempDir()

	putResp := handleRequest(request{
		Method:        http.MethodPut,
		FileName:      "/notes.txt",
		HTTPVersion:   "HTTP/1.1",
		ContentLength: 4,
		Body:          []byte("v1\r\n"),
	}, cfg)
	if putResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 on PUT, got %d", putResp.StatusCode)
	}

	postResp := handleRequest(request{
		Method:        http.MethodPost,
		FileName:      "/notes.txt",
		HTTPVersion:   "HTTP/1.1",
		ContentLength: 4,
		Body:          []byte("v2\r\n"),
	}, cfg)
	if postResp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 on POST, got %d", postResp.StatusCode)
	}
	if _, err := os.Stat(filepath.Join(cfg.PublicDir, "notes(1).txt")); err != nil {
		t.Fatalf("expected renamed file notes(1).txt: %v", err)
	}

	unauthResp := handleRequest(request{
		Method:      http.MethodDelete,
		FileName:    "/notes.txt",
		HTTPVersion: "HTTP/1.1",
	}, cfg)
	if unauthResp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 without auth, got %d", unauthResp.StatusCode)
	}

	token := base64.StdEncoding.EncodeToString([]byte(cfg.Username + ":" + cfg.Password))
	delResp := handleRequest(request{
		Method:      http.MethodDelete,
		FileName:    "/notes.txt",
		HTTPVersion: "HTTP/1.1",
		Headers:     map[string]string{"Authorization": "Basic " + token},
	}, cfg)
	if delResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on authenticated DELETE, got %d", delResp.StatusCode)
	}
}

func TestHandlePathTraversalBlocked(t *testing.T) {
	cfg := defaultConfig()
	cfg.PublicDir = t.TempDir()

	resp := handleRequest(request{
		Method:      http.MethodGet,
		FileName:    "/../../secret.txt",
		HTTPVersion: "HTTP/1.1",
	}, cfg)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for traversal, got %d", resp.StatusCode)
	}
}