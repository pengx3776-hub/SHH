package order

import (
	"context"
	"database/sql/driver"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestCancelCreatedOrderAtomically(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	buyer := "123e4567-e89b-12d3-a456-426614174002"
	id := "123e4567-e89b-12d3-a456-426614174000"
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT state FROM orders WHERE id=$1 AND buyer_id=$2 FOR UPDATE")).WithArgs(id, buyer).WillReturnRows(sqlmock.NewRows([]string{"state"}).AddRow("created"))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT EXISTS(SELECT 1 FROM chain_events WHERE order_id=$1)")).WithArgs(id).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE orders SET state='cancelled',version=version+1 WHERE id=$1 AND buyer_id=$2 AND state='created'")).WithArgs(id, buyer).WillReturnResult(driver.RowsAffected(1))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE products p SET stock_available=p.stock_available+o.stock_reserved FROM orders o WHERE o.id=$1 AND o.product_id=p.id AND o.stock_reserved>0 AND p.stock_available IS NOT NULL")).WithArgs(id).WillReturnResult(driver.RowsAffected(1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO order_audit(order_id,actor_id,action,old_state,new_state) VALUES ($1,$2,'cancel','created','cancelled')")).WithArgs(id, buyer).WillReturnResult(driver.RowsAffected(1))
	mock.ExpectCommit()
	req := httptest.NewRequest(http.MethodPost, "/orders/"+id+"/cancel", nil)
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), buyer))
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).Cancel(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCancelRejectsFundedOrNonCreatedOrder(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	buyer := "123e4567-e89b-12d3-a456-426614174002"
	id := "123e4567-e89b-12d3-a456-426614174000"
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT state FROM orders WHERE id=$1 AND buyer_id=$2 FOR UPDATE")).WithArgs(id, buyer).WillReturnRows(sqlmock.NewRows([]string{"state"}).AddRow("funded"))
	mock.ExpectRollback()
	req := httptest.NewRequest(http.MethodPost, "/orders/"+id+"/cancel", nil)
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), buyer))
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).Cancel(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("got %d, want 409", rec.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCancelRejectsUnauthenticatedBuyer(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	req := httptest.NewRequest(http.MethodPost, "/orders/123e4567-e89b-12d3-a456-426614174000/cancel", nil)
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).Cancel(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", rec.Code)
	}
}

func TestCancelRollsBackWhenInventoryRestoreFails(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	buyer := "123e4567-e89b-12d3-a456-426614174002"
	id := "123e4567-e89b-12d3-a456-426614174000"
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT state FROM orders WHERE id=$1 AND buyer_id=$2 FOR UPDATE")).WithArgs(id, buyer).WillReturnRows(sqlmock.NewRows([]string{"state"}).AddRow("created"))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT EXISTS(SELECT 1 FROM chain_events WHERE order_id=$1)")).WithArgs(id).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE orders SET state='cancelled',version=version+1 WHERE id=$1 AND buyer_id=$2 AND state='created'")).WithArgs(id, buyer).WillReturnResult(driver.RowsAffected(1))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE products p SET stock_available=p.stock_available+o.stock_reserved FROM orders o WHERE o.id=$1 AND o.product_id=p.id AND o.stock_reserved>0 AND p.stock_available IS NOT NULL")).WithArgs(id).WillReturnError(driver.ErrBadConn)
	mock.ExpectRollback()
	req := httptest.NewRequest(http.MethodPost, "/orders/"+id+"/cancel", nil)
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), buyer))
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).Cancel(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}


func TestCancelAlreadyCancelledDoesNotRestoreStockAgain(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	buyer := "123e4567-e89b-12d3-a456-426614174002"
	id := "123e4567-e89b-12d3-a456-426614174000"
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT state FROM orders WHERE id=$1 AND buyer_id=$2 FOR UPDATE")).WithArgs(id, buyer).WillReturnRows(sqlmock.NewRows([]string{"state"}).AddRow("cancelled"))
	mock.ExpectCommit()
	req := httptest.NewRequest(http.MethodPost, "/orders/"+id+"/cancel", nil)
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), buyer))
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).Cancel(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
