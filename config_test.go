package main


import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	config := defaultConfig()
	if config.PortNo != 8080 {
		t.Errorf("Expected PortNo to be 8080, but got %d", config.PortNo)
	}
	if config.MaxRequest != 50 {
		t.Errorf("Expected MaxRequest to be 50, but got %d", config.MaxRequest)
	}
	if config.MaxPayload != 1024*1024 {
		t.Errorf("Expected MaxPayload to be 1048576, but got %d", config.MaxPayload)
	}
	if config.MaxUriLength != 2048 {
		t.Errorf("Expected MaxUriLength to be 2048, but got %d", config.MaxUriLength)
	}
	if config.LogDir != "logs" || config.PublicDir != "public" {
		t.Fatalf("unexpected directories: LogDir=%q PublicDir=%q", config.LogDir, config.PublicDir)
	}
	if !config.Allowed["GET"] || !config.Allowed["POST"] {
		t.Errorf("Expected Allowed methods to include GET and POST")
	}
	if config.Allowed["PATCH"] {
		t.Errorf("Expected Allowed methods to not include PATCH")
	}
}

func TestLogFileForLevel(t *testing.T) {
	tests := []struct {
		level   string
		want    string
		wantErr bool
	}{
		{"level1", "user.log", false},
		{"level2", "debug.log", false},
		{"level3", "developer.log", false},
		{"invalid", "", true},
	}

	for _, tc := range tests {
		got, err := logFile(tc.level)
		if tc.wantErr {
			if err == nil {
				t.Errorf("level %q: expected error, got nil", tc.level)
			}
			continue
		}
		if err != nil {
			t.Errorf("level %q: unexpected error: %v", tc.level, err)
		}
		if got != tc.want {
			t.Errorf("level %q: got %q, want %q", tc.level, got, tc.want)
		}
	}

}
func TestNewLoggerWritesToTempFile(t *testing.T) {
	tmpDir := t.TempDir()
	logger, f, err := newLogger("level2", tmpDir)
	if err != nil {
		t.Fatalf("newLogger failed: %v", err)
	}
	defer func() {
		_ = f.Close()
	}()

	logger.Println("test log entry")
	_ = f.Sync()

	content, err := os.ReadFile(filepath.Join(tmpDir, "debug.log"))
	if err != nil {
		t.Fatalf("failed reading log file: %v", err)
	}
	if !strings.Contains(string(content), "test log entry") {
		t.Fatalf("expected log entry in file, got %q", string(content))
	}
}


