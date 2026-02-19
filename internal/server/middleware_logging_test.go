package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/FlynntDev/Parrot-Help-Desk/pkg/logger"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

var testLogPath string
var testLogDir string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "server-logger-tests-*")
	if err != nil {
		panic(err)
	}
	testLogDir = dir
	testLogPath = filepath.Join(testLogDir, "server.log")

	logger.InitWithConfig(logger.Config{
		Level:  "debug",
		Format: "text",
		Output: testLogPath,
	})

	code := m.Run()

	_ = logger.Close()
	_ = os.RemoveAll(testLogDir)
	os.Exit(code)
}

func newTestRouter() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(recovererMiddleware())
	r.Use(errorOnlyRequestLogger())

	r.Get("/ok", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	r.Get("/created", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})
	r.Get("/unauthorized", func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	})
	r.Get("/fail", func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "internal error", http.StatusInternalServerError)
	})
	r.Get("/panic", func(_ http.ResponseWriter, _ *http.Request) {
		panic("boom")
	})

	return r
}

func currentLogOffset(t *testing.T) int64 {
	t.Helper()

	info, err := os.Stat(testLogPath)
	if err != nil {
		if os.IsNotExist(err) {
			return 0
		}
		t.Fatalf("stat log file: %v", err)
	}

	return info.Size()
}

func logsSince(t *testing.T, offset int64) string {
	t.Helper()

	file, err := os.Open(testLogPath)
	if err != nil {
		if os.IsNotExist(err) {
			return ""
		}
		t.Fatalf("open log file: %v", err)
	}
	defer file.Close()

	if _, err := file.Seek(offset, io.SeekStart); err != nil {
		t.Fatalf("seek log file: %v", err)
	}

	data, err := io.ReadAll(file)
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}

	return string(data)
}

func TestErrorOnlyRequestLoggerSkipsNon5xx(t *testing.T) {
	router := newTestRouter()

	testCases := []struct {
		name   string
		path   string
		status int
	}{
		{name: "200", path: "/ok", status: http.StatusOK},
		{name: "201", path: "/created", status: http.StatusCreated},
		{name: "401", path: "/unauthorized", status: http.StatusUnauthorized},
		{name: "404", path: "/missing", status: http.StatusNotFound},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			offset := currentLogOffset(t)

			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			req.Header.Set("X-Request-ID", "req-"+tc.name)
			req.RemoteAddr = "10.0.0.5:1234"
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			if rec.Code != tc.status {
				t.Fatalf("expected status %d, got %d", tc.status, rec.Code)
			}

			if logs := strings.TrimSpace(logsSince(t, offset)); logs != "" {
				t.Fatalf("expected no middleware logs for non-5xx response, got: %s", logs)
			}
		})
	}
}

func TestErrorOnlyRequestLoggerLogs5xx(t *testing.T) {
	router := newTestRouter()
	offset := currentLogOffset(t)

	req := httptest.NewRequest(http.MethodGet, "/fail", nil)
	req.Header.Set("X-Request-ID", "req-500")
	req.RemoteAddr = "10.0.0.6:1234"
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rec.Code)
	}

	logs := logsSince(t, offset)

	assertContains(t, logs, "http request failed")
	assertContains(t, logs, "method=GET")
	assertContains(t, logs, "path=/fail")
	assertContains(t, logs, "status=500")
	assertContains(t, logs, "request_id=req-500")
	assertContains(t, logs, "remote_ip=10.0.0.6")
	assertContains(t, logs, "duration_ms=")
}

func TestRecovererLogsPanicOnce(t *testing.T) {
	router := newTestRouter()
	offset := currentLogOffset(t)

	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	req.Header.Set("X-Request-ID", "req-panic")
	req.RemoteAddr = "10.0.0.7:1234"
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status 500, got %d", rec.Code)
	}

	logs := logsSince(t, offset)
	assertContains(t, logs, "panic recovered")
	assertContains(t, logs, "request_id=req-panic")
	assertContains(t, logs, "remote_ip=10.0.0.7")
	assertContains(t, logs, "status=500")

	if strings.Contains(logs, "http request failed") {
		t.Fatalf("expected panic to be logged only by recoverer, got: %s", logs)
	}

	if count := strings.Count(logs, "level=ERROR"); count != 1 {
		t.Fatalf("expected exactly one error log line, got %d: %s", count, logs)
	}
}

func assertContains(t *testing.T, value string, expected string) {
	t.Helper()
	if !strings.Contains(value, expected) {
		t.Fatalf("expected %q in log output: %s", expected, value)
	}
}
