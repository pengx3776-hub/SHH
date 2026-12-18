package merchant

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPendingApplicationsRequiresAuthenticatedReviewer(t *testing.T) {
	h := Handler{}
	req := httptest.NewRequest(http.MethodGet, "/admin/merchants/pending", nil)
	rec := httptest.NewRecorder()
	h.PendingApplications(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", rec.Code)
	}
}

func TestPendingApplicationsRejectsUnsupportedMethod(t *testing.T) {
	h := Handler{}
	req := httptest.NewRequest(http.MethodPost, "/admin/merchants/pending", nil)
	rec := httptest.NewRecorder()
	h.PendingApplications(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got %d, want 405", rec.Code)
	}
}

func TestReviewHistoryRequiresAuthenticatedReviewer(t *testing.T) {
	h := Handler{}
	req := httptest.NewRequest(http.MethodGet, "/admin/merchants/00000000-0000-4000-8000-000000000001/history", nil)
	rec := httptest.NewRecorder()
	h.ReviewHistory(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", rec.Code)
	}
}
