package main

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

type request struct {
	Method         string
	FileName       string
	HTTPVersion    string
	Host           string
	UserAgent      string
	AcceptEncoding string
	Cookie         string
	Headers        map[string]string
	ContentLength  int
	Body           []byte
}

func parseRequest(requestBytes []byte) (request, error) {
	req := request{
		Headers: make(map[string]string),
	}
	if len(requestBytes) == 0 {
		return req, fmt.Errorf("empty request")
	}
	sepIdx := bytes.Index(requestBytes, []byte("\r\n\r\n"))
	if sepIdx == -1 {
		return req, fmt.Errorf("invalid request: missing header-body separator")
	}
	headerPart := string(requestBytes[:sepIdx])
	bodyPart := requestBytes[sepIdx+4:]

	lines := strings.Split(headerPart, "\r\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) == "" {
		return req, fmt.Errorf("invalid request: missing request line")
	}
	reqlineParts := strings.Fields(lines[0])
	if len(reqlineParts) != 3 {
		return req, fmt.Errorf("invalid request line: %s", lines[0])
	}
	req.Method = reqlineParts[0]
	req.FileName = reqlineParts[1]
	req.HTTPVersion = reqlineParts[2]

	for _, line := range lines[1:] {
		if line == "" {
			continue
		}
		name, value, ok := strings.Cut(line, ":")
		if !ok {
			return req, fmt.Errorf("invalid header line: %s", line)
		}
		key := strings.TrimSpace(name)
		val := strings.TrimSpace(value)
		if key == "" || val == "" {
			return req, fmt.Errorf("invalid header line: %s", line)
		}

		req.Headers[key] = val
		switch strings.ToLower(key) {
		case "host":
			req.Host = val
		case "user-agent":
			req.UserAgent = val
		case "accept-encoding":
			req.AcceptEncoding = val
		case "cookie":
			req.Cookie = val
		case "content-length":
			cl, err := strconv.Atoi(val)
			if err != nil {
				return req, fmt.Errorf("invalid Content-Length value: %s", val)
			}
			req.ContentLength = cl
		}

	}
	req.Body = append([]byte(nil), bodyPart...)
	return req, nil
}
