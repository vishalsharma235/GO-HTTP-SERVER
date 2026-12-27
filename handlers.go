package main

import (
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

var errPathEscape = errors.New("path escapes public directory")

func resolvePublicPath(cfg Config, target string) (string, error) {
	cleanTarget := strings.SplitN(target, "?", 2)[0]
	rel := strings.TrimPrefix(filepath.FromSlash(cleanTarget), string(filepath.Separator))
	rel = filepath.Clean(rel)
	if rel == "." || rel == "" {
		return "", errors.New("empty target path")
	}

	rootAbs, err := filepath.Abs(cfg.PublicDir)
	if err != nil {
		return "", err
	}
	fullAbs, err := filepath.Abs(filepath.Join(rootAbs, rel))
	if err != nil {
		return "", err
	}

	rootPrefix := rootAbs + string(filepath.Separator)
	if fullAbs != rootAbs && !strings.HasPrefix(fullAbs, rootPrefix) {
		return "", errPathEscape
	}
	return fullAbs, nil
}

func verifyBasicAuth(req request, cfg Config) bool {
	authVal := ""
	for k, v := range req.Headers {
		if strings.EqualFold(strings.TrimSpace(k), "Authorization") {
			authVal = strings.TrimSpace(v)
			break
		}
	}
	if !strings.HasPrefix(authVal, "Basic ") {
		return false
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(strings.TrimPrefix(authVal, "Basic ")))
	if err != nil {
		return false
	}
	user, pass, ok := strings.Cut(string(decoded), ":")
	if !ok {
		return false
	}
	userOK := subtle.ConstantTimeCompare([]byte(user), []byte(cfg.Username)) == 1
	passOK := subtle.ConstantTimeCompare([]byte(pass), []byte(cfg.Password)) == 1
	return userOK && passOK
}

func contentTypeForFile(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	if t := mime.TypeByExtension(ext); t != "" {
		return t
	}
	return "application/octet-stream"
}

func nextAvailablePath(fullPath string) string {
	if _, err := os.Stat(fullPath); errors.Is(err, fs.ErrNotExist) {
		return fullPath
	}
	dir := filepath.Dir(fullPath)
	base := filepath.Base(fullPath)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)

	for i := 1; ; i++ {
		candidate := filepath.Join(dir, fmt.Sprintf("%s(%d)%s", stem, i, ext))
		if _, err := os.Stat(candidate); errors.Is(err, fs.ErrNotExist) {
			return candidate
		}
	}
}

func handleRequest(req request, cfg Config) httpResponse {
	if err := validateRequest(req, cfg); err != nil {
		var vErr validationError
		if errors.As(err, &vErr) {
			var extra map[string]string
			if vErr.StatusCode == http.StatusMethodNotAllowed {
				extra = map[string]string{"Allow": "GET, HEAD, POST, PUT, DELETE"}
			}
			return buildErrorResponse(cfg, vErr.StatusCode, extra)
		}
		return buildErrorResponse(cfg, http.StatusBadRequest, nil)
	}

	fullPath, err := resolvePublicPath(cfg, req.FileName)
	if err != nil {
		if errors.Is(err, errPathEscape) {
			return buildErrorResponse(cfg, http.StatusForbidden, nil)
		}
		return buildErrorResponse(cfg, http.StatusBadRequest, nil)
	}

	switch req.Method {
	case http.MethodGet, http.MethodHead:
		info, err := os.Stat(fullPath)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return buildErrorResponse(cfg, http.StatusNotFound, nil)
			}
			return buildErrorResponse(cfg, http.StatusForbidden, nil)
		}
		if info.IsDir() {
			return buildErrorResponse(cfg, http.StatusForbidden, nil)
		}

		resp := newResponse(http.StatusOK)
		resp.setHeader("Content-Type", contentTypeForFile(fullPath))
		if modTime, ok := formatLastModified(fullPath); ok {
			resp.setHeader("Last-Modified", modTime)
		}
		resp.setCookieIfMissing(req, 60)

		if req.Method == http.MethodGet {
			data, err := os.ReadFile(fullPath)
			if err != nil {
				return buildErrorResponse(cfg, http.StatusForbidden, nil)
			}
			resp.Body = data
		} else {
			resp.setHeader("Content-Length", fmt.Sprintf("%d", info.Size()))
		}
		return resp

	case http.MethodPut:
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			return buildErrorResponse(cfg, http.StatusForbidden, nil)
		}
		existed := false
		if _, err := os.Stat(fullPath); err == nil {
			existed = true
		}
		if err := os.WriteFile(fullPath, req.Body, 0644); err != nil {
			return buildErrorResponse(cfg, http.StatusForbidden, nil)
		}
		status := http.StatusCreated
		if existed {
			status = http.StatusOK
		}
		resp := newResponse(status)
		resp.setHeader("Content-Type", contentTypeForFile(fullPath))
		resp.setCookieIfMissing(req, 60)
		return resp

	case http.MethodPost:
		if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
			return buildErrorResponse(cfg, http.StatusForbidden, nil)
		}
		targetPath := nextAvailablePath(fullPath)
		f, err := os.OpenFile(targetPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
		if err != nil {
			return buildErrorResponse(cfg, http.StatusForbidden, nil)
		}
		if _, err := f.Write(req.Body); err != nil {
			_ = f.Close()
			return buildErrorResponse(cfg, http.StatusForbidden, nil)
		}
		_ = f.Close()

		resp := newResponse(http.StatusCreated)
		resp.setHeader("Content-Type", contentTypeForFile(targetPath))
		resp.setCookieIfMissing(req, 60)
		return resp

	case http.MethodDelete:
		if !verifyBasicAuth(req, cfg) {
			return buildErrorResponse(cfg, http.StatusUnauthorized, map[string]string{
				"WWW-Authenticate": `Basic realm="GoScratch"`,
			})
		}
		if _, err := os.Stat(fullPath); err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return buildErrorResponse(cfg, http.StatusNotFound, nil)
			}
			return buildErrorResponse(cfg, http.StatusForbidden, nil)
		}
		if err := os.Remove(fullPath); err != nil {
			return buildErrorResponse(cfg, http.StatusForbidden, nil)
		}
		resp := newResponse(http.StatusOK)
		resp.setCookieIfMissing(req, 60)
		return resp

	default:
		return buildErrorResponse(cfg, http.StatusMethodNotAllowed, map[string]string{
			"Allow": "GET, HEAD, POST, PUT, DELETE",
		})
	}
}