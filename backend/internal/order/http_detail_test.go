package order

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestDetailRequiresParticipantAuthentication(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	req := httptest.NewRequest(http.MethodGet, "/orders/123e4567-e89b-12d3-a456-426614174000", nil)
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).Detail(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", rec.Code)
	}
}

func TestDetailReturnsOrderOnlyForParticipant(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	buyer := "123e4567-e89b-12d3-a456-426614174002"
	query := regexp.MustCompile(`SELECT id::text,buyer_id::text,seller_id::text,chain_id,encode\(token_address,'hex'\),amount::text,state,created_at::text,quantity,product_id::text FROM orders WHERE id=\$1 AND \(buyer_id=\$2 OR seller_id=\$2\)`)
	mock.ExpectQuery(query.String()).WithArgs("123e4567-e89b-12d3-a456-426614174000", buyer).WillReturnRows(sqlmock.NewRows([]string{"id", "buyer_id", "seller_id", "chain_id", "token_address", "amount", "state", "created_at", "quantity", "product_id"}).AddRow("123e4567-e89b-12d3-a456-426614174000", buyer, "123e4567-e89b-12d3-a456-426614174001", int64(97), "1111111111111111111111111111111111111111", "1000000", "created", "2026-12-18T12:00:00Z", int64(2), nil))
	req := httptest.NewRequest(http.MethodGet, "/orders/123e4567-e89b-12d3-a456-426614174000", nil)
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), buyer))
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).Detail(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestDetailHidesOrdersFromNonParticipants(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	actor := "123e4567-e89b-12d3-a456-426614174009"
	query := regexp.MustCompile(`SELECT id::text,buyer_id::text,seller_id::text,chain_id,encode\(token_address,'hex'\),amount::text,state,created_at::text,quantity,product_id::text FROM orders WHERE id=\$1 AND \(buyer_id=\$2 OR seller_id=\$2\)`)
	mock.ExpectQuery(query.String()).WithArgs("123e4567-e89b-12d3-a456-426614174000", actor).WillReturnRows(sqlmock.NewRows([]string{"id", "buyer_id", "seller_id", "chain_id", "token_address", "amount", "state", "created_at", "quantity", "product_id"}))
	req := httptest.NewRequest(http.MethodGet, "/orders/123e4567-e89b-12d3-a456-426614174000", nil)
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), actor))
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).Detail(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("got %d, want 404", rec.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestDetailRejectsInvalidOrderID(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	req := httptest.NewRequest(http.MethodGet, "/orders/not-a-uuid", nil)
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), "123e4567-e89b-12d3-a456-426614174002"))
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).Detail(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", rec.Code)
	}
}
