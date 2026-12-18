package merchant

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateProductRequiresAuthenticatedSession(t *testing.T) {
	h := Handler{}
	req := httptest.NewRequest(http.MethodPost, "/merchant/products", nil)
	rec := httptest.NewRecorder()
	h.CreateProduct(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", rec.Code)
	}
}
func TestPublicProductListRejectsUnsupportedMethod(t *testing.T) {
	h := Handler{}
	req := httptest.NewRequest(http.MethodPost, "/products", nil)
	rec := httptest.NewRecorder()
	h.ListProducts(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got %d, want 405", rec.Code)
	}
}
func TestPublicProductListRequiresDatabase(t *testing.T) {
	h := Handler{}
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	rec := httptest.NewRecorder()
	h.ListProducts(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("got %d, want 503", rec.Code)
	}
}
