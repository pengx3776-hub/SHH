package order

import (
	"context"
	"database/sql/driver"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestCreateHandlerPersistsOrderAndAuditAtomically(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	buyer := "123e4567-e89b-12d3-a456-426614174002"
	orderID := "123e4567-e89b-12d3-a456-426614174000"
	seller := "123e4567-e89b-12d3-a456-426614174001"
	token := []byte{0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11, 0x11}
	mock.ExpectBegin()
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO orders(id,buyer_id,seller_id,chain_id,token_address,amount,state,compliance_hold) VALUES ($1,$2,$3,$4,$5,$6,'created',true)")).WithArgs(orderID, buyer, seller, int64(97), token, "1000000").WillReturnResult(driver.RowsAffected(1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO order_audit(order_id,actor_id,action,new_state) VALUES ($1,$2,'create','created')")).WithArgs(orderID, buyer).WillReturnResult(driver.RowsAffected(1))
	mock.ExpectCommit()
	body := `{"id":"123e4567-e89b-12d3-a456-426614174000","seller_id":"123e4567-e89b-12d3-a456-426614174001","token_address":"0x1111111111111111111111111111111111111111","amount":"1000000","chain_id":97}`
	req := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(body))
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), buyer))
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).Create(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCreateHandlerRejectsOversizedBody(t *testing.T) {
	payload := `{"id":"` + strings.Repeat("a", 17*1024) + `"}`
	req := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(payload))
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), "123e4567-e89b-12d3-a456-426614174002"))
	rec := httptest.NewRecorder()
	(HTTPHandler{}).Create(rec, req)
	if rec.Code != http.StatusServiceUnavailable && rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d", rec.Code)
	}
}
