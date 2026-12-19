package order

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegisterRoutesMountsOrderEndpoints(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, nil)
	cases := []struct{ method, path string }{
		{http.MethodPost, "/api/orders"},
		{http.MethodPost, "/api/products/00000000-0000-4000-8000-000000000001/orders"},
		{http.MethodGet, "/api/orders"},
		{http.MethodGet, "/api/seller/orders"},
		{http.MethodGet, "/api/orders/00000000-0000-4000-8000-000000000001"},
		{http.MethodPost, "/api/orders/00000000-0000-4000-8000-000000000001/delivery"},
		{http.MethodPost, "/api/orders/00000000-0000-4000-8000-000000000001/confirm-receipt"},
		{http.MethodPost, "/api/orders/00000000-0000-4000-8000-000000000001/cancel"},
		{http.MethodGet, "/api/orders/00000000-0000-4000-8000-000000000001/disputes"},
		{http.MethodPost, "/api/orders/00000000-0000-4000-8000-000000000001/disputes"},
	}
	for _, tc := range cases {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s %s: got %d, want 401 without credentials", tc.method, tc.path, rec.Code)
		}
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Authorization", "Bearer test-token")
		authRec := httptest.NewRecorder()
		mux.ServeHTTP(authRec, req)
		if authRec.Code != http.StatusServiceUnavailable {
			t.Errorf("%s %s with token: got %d, want 503", tc.method, tc.path, authRec.Code)
		}
	}
}
