package order

import (
	"context"
	"net/http"
	"regexp"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestCheckoutRejectsInvalidQuantity(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, body := range []string{`{"quantity":0}`, `{"quantity":-1}`, `{"quantity":1001}`, `{"quantity":1.5}`} {
		req := httptest.NewRequest(http.MethodPost, "/api/products/test/orders", strings.NewReader(body))
		req.SetPathValue("id", "123e4567-e89b-12d3-a456-426614174000")
		req = req.WithContext(WithAuthenticatedBuyer(context.Background(), "123e4567-e89b-12d3-a456-426614174002"))
		rec := httptest.NewRecorder()
		(HTTPHandler{DB: db}).CreateFromProduct(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("body %s: got %d, want 400", body, rec.Code)
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCheckoutInsufficientStockRollsBack(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	product := "123e4567-e89b-12d3-a456-426614174000"
	buyer := "123e4567-e89b-12d3-a456-426614174002"
	seller := "123e4567-e89b-12d3-a456-426614174003"
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT p.merchant_account_id::text,p.chain_id,p.token_address,p.price_base_units::text,p.stock_available FROM products p JOIN merchant_profiles m ON m.account_id=p.merchant_account_id WHERE p.id=$1::uuid AND p.status='active' AND m.status='approved' FOR UPDATE OF p,m")).WithArgs(product).WillReturnRows(sqlmock.NewRows([]string{"seller", "chain", "token", "price", "stock"}).AddRow(seller, int64(97), make([]byte, 20), "100", int64(2)))
	mock.ExpectRollback()
	req := httptest.NewRequest(http.MethodPost, "/api/products/test/orders", strings.NewReader(`{"id":"123e4567-e89b-12d3-a456-426614174001","quantity":3}`))
	req.SetPathValue("id", product)
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), buyer))
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).CreateFromProduct(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCheckoutMultipleUnits(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	product := "123e4567-e89b-12d3-a456-426614174000"
	id := "123e4567-e89b-12d3-a456-426614174001"
	buyer := "123e4567-e89b-12d3-a456-426614174002"
	seller := "123e4567-e89b-12d3-a456-426614174003"
	token := make([]byte, 20)
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT p.merchant_account_id::text,p.chain_id,p.token_address,p.price_base_units::text,p.stock_available FROM products p JOIN merchant_profiles m ON m.account_id=p.merchant_account_id WHERE p.id=$1::uuid AND p.status='active' AND m.status='approved' FOR UPDATE OF p,m")).WithArgs(product).WillReturnRows(sqlmock.NewRows([]string{"seller", "chain", "token", "price", "stock"}).AddRow(seller, int64(97), token, "100", int64(5)))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE products SET stock_available=stock_available-$2 WHERE id=$1::uuid AND stock_available >= $2")).WithArgs(product, int64(3)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO orders(id,buyer_id,seller_id,chain_id,token_address,amount,state,compliance_hold,product_id,stock_reserved,quantity) VALUES($1::uuid,$2::uuid,$3::uuid,$4,$5,$6::numeric,'created',true,$7::uuid,$8,$9)")).WithArgs(id, buyer, seller, int64(97), token, "300", product, int64(3), int64(3)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO order_audit(order_id,actor_id,action,new_state) VALUES($1::uuid,$2::uuid,'create_from_product','created')")).WithArgs(id, buyer).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	req := httptest.NewRequest(http.MethodPost, "/api/products/test/orders", strings.NewReader(`{"id":"123e4567-e89b-12d3-a456-426614174001","quantity":3}`))
	req.SetPathValue("id", product)
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), buyer))
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).CreateFromProduct(rec, req)
	if rec.Code != http.StatusCreated || !strings.Contains(rec.Body.String(), `"amount_base_units":"300"`) || !strings.Contains(rec.Body.String(), `"quantity":3`) {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
