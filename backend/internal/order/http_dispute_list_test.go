package order

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestListDisputesRequiresOrderParticipant(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	req := httptest.NewRequest(http.MethodGet, "/orders/123e4567-e89b-12d3-a456-426614174000/disputes", nil)
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).ListDisputes(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", rec.Code)
	}
}

func TestListDisputesReturnsParticipantRecords(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	buyer := "123e4567-e89b-12d3-a456-426614174002"
	orderID := "123e4567-e89b-12d3-a456-426614174000"
	query := regexp.MustCompile(`SELECT d.id::text,d.order_id::text,d.opened_by::text,d.reason,d.evidence_refs,d.status,d.created_at::text,d.resolved_at::text FROM order_disputes d JOIN orders o ON o.id=d.order_id WHERE d.order_id=\$1 AND \(o.buyer_id=\$2 OR o.seller_id=\$2\) ORDER BY d.created_at DESC,d.id DESC`)
	mock.ExpectQuery(query.String()).WithArgs(orderID, buyer).WillReturnRows(sqlmock.NewRows([]string{"id", "order_id", "opened_by", "reason", "evidence_refs", "status", "created_at", "resolved_at"}).AddRow("123e4567-e89b-12d3-a456-426614174003", orderID, buyer, "Item not delivered and seller is unresponsive.", []byte("[]"), "open", "2026-12-18T12:00:00Z", nil))
	req := httptest.NewRequest(http.MethodGet, "/orders/"+orderID+"/disputes", nil)
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), buyer))
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).ListDisputes(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestListDisputesRejectsInvalidOrderID(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	req := httptest.NewRequest(http.MethodGet, "/orders/not-a-uuid/disputes", nil)
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), "123e4567-e89b-12d3-a456-426614174002"))
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).ListDisputes(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", rec.Code)
	}
}
