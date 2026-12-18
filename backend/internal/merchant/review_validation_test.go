package merchant

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestReviewApplicationRequiresVerifiedSession(t *testing.T) {
	r := httptest.NewRequest(http.MethodPost, "/api/admin/merchants/00000000-0000-0000-0000-000000000001/review", strings.NewReader(`{"decision":"approve","note":"approved"}`))
	r.Header.Set("X-Account-ID", "00000000-0000-0000-0000-000000000002")
	r.Header.Set("X-Role", "platform_admin")
	w := httptest.NewRecorder()
	Handler{}.ReviewApplication(w, r)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected unauthorized, got %d", w.Code)
	}
}
