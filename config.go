package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
)

type Config struct {
	PortNo       int
	MaxRequest   int
	MaxPayload   int
	MaxUriLength int
	LogLevel     string
	LogDir       string
	PublicDir    string
	ErrorDir     string
	Username     string
	Password     string
	Allowed      map[string]bool
	Media        map[string]bool
	HTTPVersions map[string]bool
}

func defaultConfig() Config {
	return Config{
		PortNo:       8080,
		MaxRequest:   50,
		MaxPayload:   1024 * 1024, // 1 MB
		MaxUriLength: 2048,
		LogLevel:     "level1",
		LogDir:       "logs",
		PublicDir:    "public",
		ErrorDir:     "errors",
		Username:     "vishal235",
		Password:     "Vishal@235",
		Allowed: map[string]bool{
			"GET":    true,
			"HEAD":   true,
			"POST":   true,
			"PUT":    true,
			"DELETE": true,
		},
		Media: map[string]bool{
			"text/html":                true,
			"text/plain":               true,
			"text/css":                 true,
			"application/javascript":   true,
			"application/json":         true,
			"image/png":                true,
			"image/jpeg":               true,
			"application/octet-stream": true,
		},
		HTTPVersions: map[string]bool{
			"HTTP/1.0": true,
			"HTTP/1.1": true,
		},
	}
}

func logFile(level string) (string, error) {
	switch level {
	case "level1":
		return "user.log", nil
	case "level2":
		return "debug.log", nil
	case "level3":
		return "developer.log", nil
	default:
		return "", fmt.Errorf("Not a valid logging level: %s", level)
	}
}

func newLogger(level string, dir string) (*log.Logger, *os.File, error) {
	filename, err := logFile(level)
	if err != nil {
		return nil, nil, err
	}
	if dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, nil, err
		}
		filename = filepath.Join(dir, filename)
	}
	f, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return nil, nil, err
	}
	return log.New(f, "", log.LstdFlags), f, nil
}
