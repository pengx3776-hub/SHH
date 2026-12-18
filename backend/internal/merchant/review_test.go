package merchant

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestReviewApplicationRequiresAuthenticatedSession(t *testing.T) {
	h := Handler{}
	req := httptest.NewRequest(http.MethodPost, "/admin/merchants/00000000-0000-4000-8000-000000000001/review", nil)
	rec := httptest.NewRecorder()
	h.ReviewApplication(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", rec.Code)
	}
}

func TestReviewApplicationRejectsUnsupportedMethod(t *testing.T) {
	h := Handler{}
	req := httptest.NewRequest(http.MethodGet, "/admin/merchants/00000000-0000-4000-8000-000000000001/review", nil)
	rec := httptest.NewRecorder()
	h.ReviewApplication(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got %d, want 405", rec.Code)
	}
}
