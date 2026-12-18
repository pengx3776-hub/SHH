package merchant

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestMerchantProtectedRoutesRequireBearerSession(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mux := http.NewServeMux()
	RegisterRoutes(mux, db)
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/api/merchant/apply"},
		{http.MethodGet, "/api/merchant/me"},
		{http.MethodPost, "/api/merchant/products"},
		{http.MethodPut, "/api/merchant/products/example"},
		{http.MethodPatch, "/api/merchant/products/example/status"},
		{http.MethodGet, "/api/admin/merchants/pending"},
		{http.MethodPost, "/api/admin/merchants/00000000-0000-0000-0000-000000000001/review"},
		{http.MethodGet, "/api/admin/merchants/00000000-0000-0000-0000-000000000001/history"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("X-Role", "platform_admin")
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, req)
			if w.Code != http.StatusUnauthorized {
				t.Fatalf("expected 401, got %d", w.Code)
			}
		})
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
