package logger

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func resetForTests(t *testing.T) {
	t.Helper()

	if err := Close(); err != nil {
		t.Fatalf("close logger: %v", err)
	}

	mu.Lock()
	globalLogger = nil
	outputCloser = nil
	explicitInit = false
	mu.Unlock()
}

func readFile(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read file %s: %v", path, err)
	}

	return string(data)
}

func TestLazyFallbackLogger(t *testing.T) {
	resetForTests(t)

	if L() == nil {
		t.Fatal("expected lazy logger to be initialized")
	}

	Info("lazy logger message")

	mu.RLock()
	defer mu.RUnlock()
	if explicitInit {
		t.Fatal("lazy fallback must not set explicit init flag")
	}
}

func TestInitWithConfigAppliesLevelAndFormat(t *testing.T) {
	resetForTests(t)

	dir := t.TempDir()
	logPath := filepath.Join(dir, "logger.json")

	InitWithConfig(Config{
		Level:  "debug",
		Format: "json",
		Output: logPath,
	})

	Debug("debug message", "key", "value")
	if err := Close(); err != nil {
		t.Fatalf("close logger: %v", err)
	}

	out := readFile(t, logPath)
	if !strings.Contains(out, "\"level\":\"DEBUG\"") {
		t.Fatalf("expected DEBUG level in log: %s", out)
	}
	if !strings.Contains(out, "\"msg\":\"debug message\"") {
		t.Fatalf("expected debug message in log: %s", out)
	}
	if !strings.Contains(out, "\"key\":\"value\"") {
		t.Fatalf("expected key field in log: %s", out)
	}
}

func TestExplicitInitOverridesLazyFallback(t *testing.T) {
	resetForTests(t)

	_ = L()

	dir := t.TempDir()
	logPath := filepath.Join(dir, "override.log")

	InitWithConfig(Config{
		Level:  "info",
		Format: "text",
		Output: logPath,
	})

	Info("explicit init wins")
	if err := Close(); err != nil {
		t.Fatalf("close logger: %v", err)
	}

	out := readFile(t, logPath)
	if !strings.Contains(out, "explicit init wins") {
		t.Fatalf("expected message in explicit output file: %s", out)
	}
}

func TestInitWithConfigOneTime(t *testing.T) {
	resetForTests(t)

	dir := t.TempDir()
	firstPath := filepath.Join(dir, "first.log")
	secondPath := filepath.Join(dir, "second.log")

	InitWithConfig(Config{Output: firstPath})
	InitWithConfig(Config{Output: secondPath})

	Info("first logger only")
	if err := Close(); err != nil {
		t.Fatalf("close logger: %v", err)
	}

	first := readFile(t, firstPath)
	if !strings.Contains(first, "first logger only") {
		t.Fatalf("expected log in first file: %s", first)
	}

	second, err := os.ReadFile(secondPath)
	if err == nil && strings.TrimSpace(string(second)) != "" {
		t.Fatalf("expected second file to stay empty, got: %s", second)
	}
	if err != nil && !os.IsNotExist(err) {
		t.Fatalf("unexpected read error for second file: %v", err)
	}
}

func TestInitWrapperBackwardCompatibility(t *testing.T) {
	resetForTests(t)

	dir := t.TempDir()
	logPath := filepath.Join(dir, "compat.log")

	Init(logPath)
	Info("compat init message")
	if err := Close(); err != nil {
		t.Fatalf("close logger: %v", err)
	}

	out := readFile(t, logPath)
	if !strings.Contains(out, "compat init message") {
		t.Fatalf("expected log in compatibility file: %s", out)
	}
}

func TestCloseIdempotent(t *testing.T) {
	resetForTests(t)

	if err := Close(); err != nil {
		t.Fatalf("first close should not fail: %v", err)
	}

	if err := Close(); err != nil {
		t.Fatalf("second close should not fail: %v", err)
	}
}
