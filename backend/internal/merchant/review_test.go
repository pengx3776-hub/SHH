package merchant

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/pengx3776-hub/SHH/backend/internal/auth"
)

func TestReviewApplicationRequiresAuthenticatedSession(t *testing.T) {
	h:=Handler{}
	req:=httptest.NewRequest(http.MethodPost,"/admin/merchants/00000000-0000-4000-8000-000000000001/review",nil)
	rec:=httptest.NewRecorder()
	h.ReviewApplication(rec,req)
	if rec.Code!=http.StatusUnauthorized { t.Fatalf("got %d, want 401",rec.Code) }
}

func TestReviewApplicationRequiresDatabase(t *testing.T) {
	h:=Handler{}
	req:=httptest.NewRequest(http.MethodPost,"/admin/merchants/00000000-0000-4000-8000-000000000001/review",nil)
	req=req.WithContext(auth.ContextWithSessionForTest(req.Context(), auth.SessionIdentity{AccountID:"00000000-0000-4000-8000-000000000002"}))
	rec:=httptest.NewRecorder()
	h.ReviewApplication(rec,req)
	if rec.Code!=http.StatusServiceUnavailable { t.Fatalf("got %d, want 503",rec.Code) }
}
