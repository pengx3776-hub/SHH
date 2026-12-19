package merchant

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRegisterRoutesMountsExpectedEndpoints(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, nil)
	cases := []struct {
		method, path string
		want         int
	}{
		{"GET", "/api/products", http.StatusServiceUnavailable},
		{"POST", "/api/merchant/apply", http.StatusUnauthorized},
		{"GET", "/api/admin/merchants/pending", http.StatusUnauthorized},
		{"GET", "/api/merchant/me", http.StatusUnauthorized},
	}
	for _, tc := range cases {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if tc.want == http.StatusUnauthorized {
			authReq := httptest.NewRequest(tc.method, tc.path, nil)
			authReq.Header.Set("Authorization", "Bearer test-token")
			authRec := httptest.NewRecorder()
			mux.ServeHTTP(authRec, authReq)
			if authRec.Code != http.StatusServiceUnavailable {
				t.Errorf("%s %s with token: got %d want 503", tc.method, tc.path, authRec.Code)
			}
		}
		if rec.Code != tc.want {
			t.Errorf("%s %s: got %d want %d", tc.method, tc.path, rec.Code, tc.want)
		}
	}
}
