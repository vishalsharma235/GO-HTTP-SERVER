package main

import (
	"bufio"
	"context"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReadRawHTTPRequestWithBody(t *testing.T) {
	raw := "POST /items HTTP/1.1\r\nHost: localhost\r\nContent-Length: 4\r\n\r\nping"
	connA, connB := net.Pipe()
	defer func() {
		_ = connA.Close()
		_ = connB.Close()
	}()

	go func() {
		_, _ = connA.Write([]byte(raw[:20]))
		_, _ = connA.Write([]byte(raw[20:]))
		_ = connA.Close()
	}()

	reqBytes, err := readRawHTTPRequest(bufio.NewReader(connB), 1024)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasSuffix(string(reqBytes), "\r\n\r\nping") {
		t.Fatalf("expected full body in request, got %q", string(reqBytes))
	}
}

func TestHandleConnGetAndHead(t *testing.T) {
	cfg := defaultConfig()
	cfg.PublicDir = t.TempDir()

	content := "hello from server"
	if err := os.WriteFile(filepath.Join(cfg.PublicDir, "index.txt"), []byte(content), 0644); err != nil {
		t.Fatalf("write test file: %v", err)
	}

	srv := newTCPServer(cfg, nil)

	client, serverConn := net.Pipe()
	defer func() { _ = client.Close() }()

	done := make(chan struct{})
	go func() {
		defer close(done)
		srv.handleConn(serverConn)
	}()

	req := "GET /index.txt HTTP/1.1\r\nHost: localhost:8080\r\n\r\n"
	if _, err := client.Write([]byte(req)); err != nil {
		t.Fatalf("write GET request: %v", err)
	}

	buf := make([]byte, 4096)
	_ = client.SetReadDeadline(time.Now().Add(2 * time.Second))
	n, err := client.Read(buf)
	if err != nil {
		t.Fatalf("read response: %v", err)
	}
	<-done

	resp := string(buf[:n])
	if !strings.HasPrefix(resp, "HTTP/1.1 200 OK\r\n") {
		t.Fatalf("expected 200 OK, got %q", resp)
	}
	if !strings.HasSuffix(resp, "\r\n\r\n"+content) {
		t.Fatalf("expected response body %q, got %q", content, resp)
	}
}

func TestServeReturns503WhenSemaphoreFull(t *testing.T) {
	cfg := defaultConfig()
	cfg.MaxRequest = 1
	cfg.PublicDir = t.TempDir()

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	srv := newTCPServer(cfg, nil)
	// Occupy the single concurrency slot to force 503 on the next connection.
	srv.sem <- struct{}{}

	serveDone := make(chan error, 1)
	go func() {
		serveDone <- srv.serve(ctx, ln)
	}()

	conn, err := net.DialTimeout("tcp", ln.Addr().String(), 2*time.Second)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer func() { _ = conn.Close() }()

	_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 4096)
	n, err := conn.Read(buf)
	if err != nil {
		t.Fatalf("read 503 response: %v", err)
	}

	resp := string(buf[:n])
	if !strings.Contains(resp, "HTTP/1.1 503 Service Unavailable\r\n") {
		t.Fatalf("expected 503 status line, got %q", resp)
	}
	if !strings.Contains(strings.ToLower(resp), "retry-after:") {
		t.Fatalf("expected Retry-After header, got %q", resp)
	}

	<-srv.sem
	cancel()
	if err := <-serveDone; err != nil && err != net.ErrClosed {
		t.Fatalf("serve error: %v", err)
	}
	_ = http.StatusServiceUnavailable
}