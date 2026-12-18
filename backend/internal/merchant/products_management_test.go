package merchant

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUpdateProductRequiresAuthenticatedSession(t *testing.T) {
	h := Handler{}
	req := httptest.NewRequest(http.MethodPut, "/merchant/products/00000000-0000-0000-0000-000000000001", nil)
	rec := httptest.NewRecorder()
	h.UpdateProduct(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", rec.Code)
	}
}
func TestSetProductStatusRequiresAuthenticatedSession(t *testing.T) {
	h := Handler{}
	req := httptest.NewRequest(http.MethodPatch, "/merchant/products/00000000-0000-0000-0000-000000000001", nil)
	rec := httptest.NewRecorder()
	h.SetProductStatus(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", rec.Code)
	}
}
func TestSetProductStatusRejectsUnsupportedMethod(t *testing.T) {
	h := Handler{}
	req := httptest.NewRequest(http.MethodPost, "/merchant/products/00000000-0000-0000-0000-000000000001/status", nil)
	rec := httptest.NewRecorder()
	h.SetProductStatus(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got %d, want 405", rec.Code)
	}
}
