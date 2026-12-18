package merchant

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestApplyRequiresAuthenticatedSession(t *testing.T) {
	h := Handler{}
	req := httptest.NewRequest(http.MethodPost, "/merchant/apply", strings.NewReader(`{"store_name":"Test Store","slug":"test-store","category":"software","description":"A valid description longer than twenty chars","public_contact":"seller@example.test"}`))
	rec := httptest.NewRecorder()
	h.Apply(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", rec.Code)
	}
}
func TestMineRequiresAuthenticatedSession(t *testing.T) {
	h := Handler{}
	req := httptest.NewRequest(http.MethodGet, "/merchant/me", nil)
	rec := httptest.NewRecorder()
	h.Mine(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", rec.Code)
	}
}
func TestApplyRejectsUnsupportedMethod(t *testing.T) {
	h := Handler{}
	req := httptest.NewRequest(http.MethodGet, "/merchant/apply", nil)
	rec := httptest.NewRecorder()
	h.Apply(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got %d, want 405", rec.Code)
	}
}
