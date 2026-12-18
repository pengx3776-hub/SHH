package merchant

import (
    "database/sql"
    "net/http"
    "testing"
)

func TestRegisterRoutesMountsExpectedEndpoints(t *testing.T) {
    mux := http.NewServeMux()
    RegisterRoutes(mux, nil)
    cases := []struct { method, path string; want int }{
        {"GET", "/api/products", http.StatusServiceUnavailable},
        {"POST", "/api/merchant/apply", http.StatusServiceUnavailable},
        {"GET", "/api/admin/merchants/pending", http.StatusServiceUnavailable},
        {"GET", "/api/merchant/me", http.StatusServiceUnavailable},
    }
    for _, tc := range cases {
        req := httptest.NewRequest(tc.method, tc.path, nil)
        rec := httptest.NewRecorder()
        mux.ServeHTTP(rec, req)
        if rec.Code != tc.want { t.Errorf("%s %s: got %d want %d", tc.method, tc.path, rec.Code, tc.want) }
    }
}

var _ *sql.DB
