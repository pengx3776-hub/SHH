package merchant

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProductReviewRequiresSession(t *testing.T) {
	mux := http.NewServeMux()
	RegisterRoutes(mux, nil)
	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodPost, "/api/admin/products/123e4567-e89b-12d3-a456-426614174000/review"},
		{http.MethodGet, "/api/merchant/products/123e4567-e89b-12d3-a456-426614174000/review-history"},
	} {
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(tc.method, tc.path, nil))
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("%s: got %d, want 401", tc.path, rec.Code)
		}
	}
}
