package logger

import (
	"bytes"
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
	"testing"
)

// helper function to override logger output
func withLoggerOutput(_ *testing.T, fn func(out io.Writer)) string {
	var buf bytes.Buffer
	// Set Debug level for handler
	opts := &slog.HandlerOptions{Level: slog.LevelDebug}
	handler := slog.NewTextHandler(&buf, opts)
	logger = slog.New(handler)
	defer func() { logger = nil }()

	fn(&buf)
	return buf.String()
}

func TestDebugLog(t *testing.T) {
	out := withLoggerOutput(t, func(_ io.Writer) {
		Debug("debug message", "key", "value")
	})
	if !strings.Contains(out, "debug message") || !strings.Contains(out, "key=value") {
		t.Errorf("Debug log not found in output: %s", out)
	}
}

func TestInfoLog(t *testing.T) {
	out := withLoggerOutput(t, func(_ io.Writer) {
		Info("info message", "foo", 42)
	})
	if !strings.Contains(out, "info message") || !strings.Contains(out, "foo=42") {
		t.Errorf("Info log not found in output: %s", out)
	}
}

func TestWarnLog(t *testing.T) {
	out := withLoggerOutput(t, func(_ io.Writer) {
		Warn("warn message", "bar", true)
	})
	if !strings.Contains(out, "warn message") || !strings.Contains(out, "bar=true") {
		t.Errorf("Warn log not found in output: %s", out)
	}
}

func TestErrorLog(t *testing.T) {
	out := withLoggerOutput(t, func(_ io.Writer) {
		Error("error message", errors.New("fail"), "user", "test")
	})
	if !strings.Contains(out, "error message") || !strings.Contains(out, "user=test") || !strings.Contains(out, "fail") {
		t.Errorf("Error log not found in output: %s", out)
	}
}

func TestInitWithFile(t *testing.T) {
	tmpFile, err := os.CreateTemp("", "logtest")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	// Reset once to allow logger reinitialization
	once = sync.Once{}
	Init(tmpFile.Name())
	Info("file log test", "foo", "bar")

	data, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		t.Fatalf("failed to read log file: %v", err)
	}
	if !strings.Contains(string(data), "file log test") || !strings.Contains(string(data), "foo=bar") {
		t.Errorf("Log not written to file: %s", string(data))
	}
}
