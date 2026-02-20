package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
)

type metricsTestModule struct{}

func (metricsTestModule) RegisterPublicRoutes(r chi.Router) {
	r.Get("/users/{id}", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
}

func TestNewRouterHealthz(t *testing.T) {
	router := NewRouter(RouterConfig{})

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}

	if strings.TrimSpace(rec.Body.String()) != "ok" {
		t.Fatalf("expected body %q, got %q", "ok", rec.Body.String())
	}
}

func TestNewRouterMetricsEndpoint(t *testing.T) {
	router := NewRouter(RouterConfig{}, metricsTestModule{})

	// Generate at least one observed request so custom metrics are present.
	reqObserved := httptest.NewRequest(http.MethodGet, "/users/42", nil)
	recObserved := httptest.NewRecorder()
	router.ServeHTTP(recObserved, reqObserved)

	reqMetrics := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	recMetrics := httptest.NewRecorder()
	router.ServeHTTP(recMetrics, reqMetrics)

	if recMetrics.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, recMetrics.Code)
	}

	contentType := recMetrics.Header().Get("Content-Type")
	if !strings.HasPrefix(contentType, "text/plain") {
		t.Fatalf("expected Prometheus text/plain content type, got %q", contentType)
	}

	body, err := io.ReadAll(recMetrics.Body)
	if err != nil {
		t.Fatalf("read metrics response body: %v", err)
	}
	metricsText := string(body)

	assertContains(t, metricsText, "parrot_http_requests_total")
	assertContains(t, metricsText, "parrot_http_request_duration_seconds")
}

func TestMetricsMiddlewareUsesRoutePatternLabel(t *testing.T) {
	router := NewRouter(RouterConfig{}, metricsTestModule{})

	reqObserved := httptest.NewRequest(http.MethodGet, "/users/12345", nil)
	recObserved := httptest.NewRecorder()
	router.ServeHTTP(recObserved, reqObserved)

	reqMetrics := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	recMetrics := httptest.NewRecorder()
	router.ServeHTTP(recMetrics, reqMetrics)

	body, err := io.ReadAll(recMetrics.Body)
	if err != nil {
		t.Fatalf("read metrics response body: %v", err)
	}
	metricsText := string(body)

	assertContains(t, metricsText, `route="/users/{id}"`)
	if strings.Contains(metricsText, `route="/users/12345"`) {
		t.Fatalf("expected route label to use route pattern, got concrete id in metrics")
	}
}
