package order

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestListRequiresAuthenticatedBuyer(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	req := httptest.NewRequest(http.MethodGet, "/orders", nil)
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).List(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", rec.Code)
	}
}

func TestListRejectsInvalidPagination(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	req := httptest.NewRequest(http.MethodGet, "/orders?limit=1000", nil)
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), "123e4567-e89b-12d3-a456-426614174002"))
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).List(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", rec.Code)
	}
}

func TestListReturnsOnlyBuyerOrdersWithBoundedPagination(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	buyer := "123e4567-e89b-12d3-a456-426614174002"
	query := regexp.MustCompile(`SELECT id::text,seller_id::text,chain_id,encode\(token_address,'hex'\),amount::text,state,created_at::text,quantity,product_id::text FROM orders WHERE buyer_id=\$1 ORDER BY created_at DESC,id DESC LIMIT \$2 OFFSET \$3`)
	mock.ExpectQuery(query.String()).WithArgs(buyer, 10, 20).WillReturnRows(sqlmock.NewRows([]string{"id", "seller_id", "chain_id", "token_address", "amount", "state", "created_at", "quantity", "product_id"}).AddRow("123e4567-e89b-12d3-a456-426614174000", "123e4567-e89b-12d3-a456-426614174001", int64(97), "1111111111111111111111111111111111111111", "1000000", "created", "2026-12-18T12:00:00Z", int64(2), nil))
	req := httptest.NewRequest(http.MethodGet, "/orders?limit=10&offset=20", nil)
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), buyer))
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).List(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestListRejectsWrongMethod(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	req := httptest.NewRequest(http.MethodPost, "/orders", nil)
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), "123e4567-e89b-12d3-a456-426614174002"))
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).List(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("got %d, want 405", rec.Code)
	}
}
