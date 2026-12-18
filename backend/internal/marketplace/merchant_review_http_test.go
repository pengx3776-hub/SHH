package marketplace

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMerchantReviewHTTPRejectsInvalidRequests(t *testing.T) {
	for _, tc := range []struct {
		name, method, body string
		auth MerchantReviewAuthorizer
		want int
	}{
		{"wrong method", http.MethodGet, "", nil, http.StatusMethodNotAllowed},
		{"missing auth", http.MethodPost, "{}", nil, http.StatusForbidden},
		{"malformed JSON", http.MethodPost, "{", testMerchantReviewAuthorizer{}, http.StatusBadRequest},
		{"unknown field", http.MethodPost, `{"reviewer_id":"admin"}`, testMerchantReviewAuthorizer{}, http.StatusBadRequest},
		{"trailing JSON", http.MethodPost, "{}{}", testMerchantReviewAuthorizer{}, http.StatusBadRequest},
		{"oversized", http.MethodPost, strings.Repeat(" ", 17000)+"{}", testMerchantReviewAuthorizer{}, http.StatusBadRequest},
		{"unauthorized", http.MethodPost, "{}", testMerchantReviewAuthorizer{}, http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			r := httptest.NewRequest(tc.method, "/merchant/review", strings.NewReader(tc.body))
			MerchantReviewHandler(nil, tc.auth).ServeHTTP(w, r)
			if w.Code != tc.want {
				t.Fatalf("status = %d, want %d", w.Code, tc.want)
			}
		})
	}
}
