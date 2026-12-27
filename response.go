package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type httpResponse struct {
	StatusCode int
	Reason     string
	Headers    map[string]string
	Body       []byte
}

func newResponse(statusCode int) httpResponse {
	reason := http.StatusText(statusCode)
	if reason == "" {
		reason = "Unknown"
	}
	return httpResponse{
		StatusCode: statusCode,
		Reason:     reason,
		Headers: map[string]string{
			"Date":       time.Now().UTC().Format(http.TimeFormat),
			"Server":     "GoScratch/0.1",
			"Connection": "close",
		},
	}
}

func (r *httpResponse) setHeader(key, value string) {
	if r.Headers == nil {
		r.Headers = make(map[string]string)
	}
	r.Headers[key] = value
}

func (r *httpResponse) setCookieIfMissing(req request, maxAgeSec int) {
	if strings.TrimSpace(req.Cookie) != "" {
		return
	}
	id := newCookieID()
	r.setHeader("Set-Cookie", fmt.Sprintf("id=%s; Max-Age=%d; Path=/", id, maxAgeSec))
}

func newCookieID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return strconv.FormatInt(time.Now().UTC().UnixNano(), 16)
	}
	return hex.EncodeToString(buf)
}

func formatLastModified(path string) (string, bool) {
	info, err := os.Stat(path)
	if err != nil {
		return "", false
	}
	return info.ModTime().UTC().Format(http.TimeFormat), true
}

func (r *httpResponse) serialize() []byte {
	body := r.Body
	if body == nil {
		body = []byte{}
	}
	r.setHeader("Content-Length", strconv.Itoa(len(body)))

	var b strings.Builder
	fmt.Fprintf(&b, "HTTP/1.1 %d %s\r\n", r.StatusCode, r.Reason)
	for k, v := range r.Headers {
		fmt.Fprintf(&b, "%s: %s\r\n", k, v)
	}
	b.WriteString("\r\n")

	out := make([]byte, 0, b.Len()+len(body))
	out = append(out, b.String()...)
	out = append(out, body...)
	return out
}

func errorPageFile(statusCode int) string {
	switch statusCode {
	case http.StatusUnauthorized:
		return "401_Unauthorized.html"
	case http.StatusForbidden:
		return "403_Forbidden.html"
	case http.StatusNotFound:
		return "404_NotFound.html"
	case http.StatusMethodNotAllowed:
		return "405_NotAllowed.html"
	case http.StatusLengthRequired:
		return "411_Length.html"
	case http.StatusRequestEntityTooLarge:
		return "413_Payload.html"
	case http.StatusRequestURITooLong:
		return "414_URI_tooLong.html"
	case http.StatusUnsupportedMediaType:
		return "415_Unsupported.html"
	case http.StatusServiceUnavailable:
		return "503_ServiceUnavailable.html"
	case http.StatusHTTPVersionNotSupported:
		return "505_version.html"
	default:
		return ""
	}
}

func readErrorPageFromDir(dir, page string) ([]byte, bool) {
	if strings.TrimSpace(dir) == "" || page == "" {
		return nil, false
	}

	cleanDir := filepath.Clean(dir)
	cleanPage := filepath.Base(filepath.Clean(page))
	fullPath := filepath.Join(cleanDir, cleanPage)

	rel, err := filepath.Rel(cleanDir, fullPath)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return nil, false
	}

	data, err := os.ReadFile(fullPath)
	if err != nil {
		return nil, false
	}
	return data, true
}

func buildErrorResponse(cfg Config, statusCode int, extraHeaders map[string]string) httpResponse {
	resp := newResponse(statusCode)
	for k, v := range extraHeaders {
		resp.setHeader(k, v)
	}

	if page := errorPageFile(statusCode); page != "" {
		if data, ok := readErrorPageFromDir(cfg.ErrorDir, page); ok {
			resp.Body = data
			resp.setHeader("Content-Type", "text/html; charset=utf-8")
			return resp
		}
		if data, ok := readErrorPageFromDir(cfg.PublicDir, page); ok {
			resp.Body = data
			resp.setHeader("Content-Type", "text/html; charset=utf-8")
			return resp
		}
	}

	resp.Body = []byte(fmt.Sprintf("<h1>%d %s</h1>\n", statusCode, resp.Reason))
	resp.setHeader("Content-Type", "text/html; charset=utf-8")
	return resp
}
