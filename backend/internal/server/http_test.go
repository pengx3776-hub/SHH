package server

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLiveHealthDoesNotRequireDatabase(t *testing.T) {
	h := NewHandler(nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health/live", nil))
	if rec.Code != http.StatusOK { t.Fatalf("got %d, want 200", rec.Code) }
}

func TestReadyHealthFailsClosedWithoutDatabase(t *testing.T) {
	h := NewHandler(nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health/ready", nil))
	if rec.Code != http.StatusServiceUnavailable { t.Fatalf("got %d, want 503", rec.Code) }
}

func TestMerchantRoutesAreMounted(t *testing.T) {
	h := NewHandler(nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/products", nil))
	if rec.Code != http.StatusServiceUnavailable { t.Fatalf("got %d, want 503", rec.Code) }
}
