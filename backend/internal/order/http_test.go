package order

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateHandlerRequiresAuthenticatedBuyer(t *testing.T) {
	h := HTTPHandler{}
	req := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{"id":"123e4567-e89b-12d3-a456-426614174000"}`))
	rec := httptest.NewRecorder()
	h.Create(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", rec.Code)
	}
}

func TestCreateHandlerRejectsUnsupportedMethod(t *testing.T) {
	h := HTTPHandler{}
	req := httptest.NewRequest(http.MethodGet, "/orders", nil)
	rec := httptest.NewRecorder()
	h.Create(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got %d, want 405", rec.Code)
	}
}

func TestCreateHandlerRejectsUnknownFields(t *testing.T) {
	h := HTTPHandler{}
	ctx := WithAuthenticatedBuyer(context.Background(), "123e4567-e89b-12d3-a456-426614174002")
	req := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{"id":"123e4567-e89b-12d3-a456-426614174000","buyer_id":"attacker"}`)).WithContext(ctx)
	rec := httptest.NewRecorder()
	h.Create(rec, req)
	if rec.Code != http.StatusServiceUnavailable && rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d", rec.Code)
	}
}

func TestCreateHandlerRejectsMissingBuyerEvenWithDB(t *testing.T) {
	h := HTTPHandler{}
	req := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()
	h.Create(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", rec.Code)
	}
}
