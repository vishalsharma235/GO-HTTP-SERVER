package main

import (
	"fmt"
	"net/http"
	"strings"
)

type validationError struct {
	StatusCode int
	Message    string
}

func (e validationError) Error() string {
	return e.Message
}

func validateRequest(req request, cfg Config) error {
	method := strings.TrimSpace(req.Method)
	if method == "" {
		return validationError{
			StatusCode: http.StatusBadRequest, // 400
			Message:    "invalid request: missing method",
		}
	}
	if len(cfg.Allowed) > 0 && !cfg.Allowed[method] {
		return validationError{
			StatusCode: http.StatusMethodNotAllowed, // 405
			Message:    fmt.Sprintf("invalid request: method %q not allowed", method),
		}
	}

	version := strings.TrimSpace(req.HTTPVersion)
	if version == "" {
		return validationError{
			StatusCode: http.StatusBadRequest, // 400
			Message:    "invalid request: missing HTTP version",
		}
	}
	if len(cfg.HTTPVersions) > 0 && !cfg.HTTPVersions[version] {
		return validationError{
			StatusCode: http.StatusHTTPVersionNotSupported, // 505
			Message:    fmt.Sprintf("invalid request: HTTP version %q not supported", version),
		}
	}

	if req.FileName == "" {
		return validationError{
			StatusCode: http.StatusBadRequest, // 400
			Message:    "invalid request: missing target path",
		}
	}
	if !strings.HasPrefix(req.FileName, "/") {
		return validationError{
			StatusCode: http.StatusBadRequest, // 400
			Message:    fmt.Sprintf("invalid request: target path %q must start with '/'", req.FileName),
		}
	}
	if cfg.MaxUriLength > 0 && len(req.FileName) > cfg.MaxUriLength {
		return validationError{
			StatusCode: http.StatusRequestURITooLong, // 414
			Message:    fmt.Sprintf("invalid request: URI length %d exceeds max %d", len(req.FileName), cfg.MaxUriLength),
		}
	}

	if req.ContentLength < 0 {
		return validationError{
			StatusCode: http.StatusBadRequest, // 400
			Message:    fmt.Sprintf("invalid request: negative Content-Length %d", req.ContentLength),
		}
	}
	if cfg.MaxPayload > 0 {
		if req.ContentLength > cfg.MaxPayload {
			return validationError{
				StatusCode: http.StatusRequestEntityTooLarge, // 413
				Message:    fmt.Sprintf("invalid request: Content-Length %d exceeds max payload %d", req.ContentLength, cfg.MaxPayload),
			}
		}
		if len(req.Body) > cfg.MaxPayload {
			return validationError{
				StatusCode: http.StatusRequestEntityTooLarge, // 413
				Message:    fmt.Sprintf("invalid request: body length %d exceeds max payload %d", len(req.Body), cfg.MaxPayload),
			}
		}
	}
	if req.ContentLength > 0 && len(req.Body) != req.ContentLength {
		return validationError{
			StatusCode: http.StatusBadRequest, // 400
			Message:    fmt.Sprintf("invalid request: body length %d does not match Content-Length %d", len(req.Body), req.ContentLength),
		}
	}

	if len(cfg.Media) > 0 {
		for k, v := range req.Headers {
			if strings.EqualFold(strings.TrimSpace(k), "Content-Type") {
				mediaType := strings.TrimSpace(v)
				if idx := strings.Index(mediaType, ";"); idx != -1 {
					mediaType = strings.TrimSpace(mediaType[:idx])
				}
				mediaType = strings.ToLower(mediaType)
				if mediaType == "" || !cfg.Media[mediaType] {
					return validationError{
						StatusCode: http.StatusUnsupportedMediaType, // 415
						Message:    fmt.Sprintf("invalid request: unsupported media type %q", mediaType),
					}
				}
			}
		}
	}

	return nil
}