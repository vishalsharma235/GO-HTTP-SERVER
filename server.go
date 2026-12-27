package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

type tcpServer struct {
	cfg    Config
	logger *log.Logger
	sem    chan struct{}
	wg     sync.WaitGroup
}

func newTCPServer(cfg Config, logger *log.Logger) *tcpServer {
	maxReq := cfg.MaxRequest
	if maxReq <= 0 {
		maxReq = 50
	}
	return &tcpServer{
		cfg:    cfg,
		logger: logger,
		sem:    make(chan struct{}, maxReq),
	}
}

func (s *tcpServer) logf(format string, args ...any) {
	if s.logger != nil {
		s.logger.Printf(format, args...)
	}
}

func (s *tcpServer) serve(ctx context.Context, ln net.Listener) error {
	stopWatch := make(chan struct{})
	go func() {
		select {
		case <-ctx.Done():
			_ = ln.Close()
		case <-stopWatch:
		}
	}()
	defer close(stopWatch)

	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil || errors.Is(err, net.ErrClosed) {
				s.wg.Wait()
				return nil
			}
			s.logf("accept error: %v", err)
			continue
		}

		select {
		case s.sem <- struct{}{}:
			s.wg.Add(1)
			go func(c net.Conn) {
				defer func() {
					<-s.sem
					s.wg.Done()
				}()
				s.handleConn(c)
			}(conn)
		default:
			retryAfter := strconv.Itoa(rand.Intn(591) + 10)
			resp := buildErrorResponse(s.cfg, http.StatusServiceUnavailable, map[string]string{
				"Retry-After": retryAfter,
				"Connection":  "close",
			})
			_, _ = conn.Write(resp.serialize())
			_ = conn.Close()
			s.logf("503 Service Unavailable from %s (Retry-After: %s)", conn.RemoteAddr(), retryAfter)
		}
	}
}

func (s *tcpServer) handleConn(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	_ = conn.SetDeadline(time.Now().Add(30 * time.Second))

	reader := bufio.NewReader(conn)
	rawReq, err := readRawHTTPRequest(reader, s.cfg.MaxPayload)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, errPayloadExceeded) {
			status = http.StatusRequestEntityTooLarge
		}
		resp := buildErrorResponse(s.cfg, status, nil)
		_, _ = conn.Write(resp.serialize())
		s.logf("%s -> %d (%v)", conn.RemoteAddr(), status, err)
		return
	}

	req, err := parseRequest(rawReq)
	if err != nil {
		resp := buildErrorResponse(s.cfg, http.StatusBadRequest, nil)
		_, _ = conn.Write(resp.serialize())
		s.logf("%s -> 400 (%v)", conn.RemoteAddr(), err)
		return
	}

	resp := handleRequest(req, s.cfg)
	payload := resp.serialize()
	if resp.StatusCode == http.StatusOK && req.Method == http.MethodHead {
		// Keep Content-Length header accurate if a file exists, without sending a body.
		if fullPath, pErr := resolvePublicPath(s.cfg, req.FileName); pErr == nil {
			if info, sErr := os.Stat(fullPath); sErr == nil && !info.IsDir() {
				resp.setHeader("Content-Length", fmt.Sprintf("%d", info.Size()))
				resp.Body = nil
				payload = resp.serialize()
			}
		}
	}

	_, _ = conn.Write(payload)
	s.logf("%s %s %s -> %d", conn.RemoteAddr(), req.Method, req.FileName, resp.StatusCode)
	fmt.Printf("%s %s %s -> %d\n", conn.RemoteAddr(), req.Method, req.FileName, resp.StatusCode)
}

var errPayloadExceeded = errors.New("request payload exceeds MaxPayload")

func readRawHTTPRequest(r *bufio.Reader, maxPayload int) ([]byte, error) {
	var buf strings.Builder
	for {
		line, err := r.ReadString('\n')
		buf.WriteString(line)
		if err != nil {
			if errors.Is(err, io.EOF) && buf.Len() > 0 {
				break
			}
			return nil, err
		}
		if strings.HasSuffix(buf.String(), "\r\n\r\n") {
			break
		}
		if buf.Len() > 64*1024 {
			return nil, errors.New("headers too large")
		}
	}

	headerBytes := []byte(buf.String())
	contentLen := parseContentLengthFromHeaders(headerBytes)
	if contentLen < 0 {
		return nil, errors.New("invalid Content-Length")
	}
	if maxPayload > 0 && contentLen > maxPayload {
		return nil, errPayloadExceeded
	}

	if contentLen == 0 {
		return headerBytes, nil
	}

	body := make([]byte, contentLen)
	if _, err := io.ReadFull(r, body); err != nil {
		return nil, err
	}

	out := make([]byte, 0, len(headerBytes)+len(body))
	out = append(out, headerBytes...)
	out = append(out, body...)
	return out, nil
}

func parseContentLengthFromHeaders(raw []byte) int {
	sep := strings.Index(string(raw), "\r\n\r\n")
	if sep == -1 {
		return 0
	}
	lines := strings.Split(string(raw[:sep]), "\r\n")
	for _, line := range lines[1:] {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(k), "Content-Length") {
			val, err := strconv.Atoi(strings.TrimSpace(v))
			if err != nil {
				return -1
			}
			return val
		}
	}
	return 0
}
