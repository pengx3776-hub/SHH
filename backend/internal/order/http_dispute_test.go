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

func TestOpenDisputePersistsDisputeAndStateAtomically(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	buyer := "123e4567-e89b-12d3-a456-426614174002"
	orderID := "123e4567-e89b-12d3-a456-426614174000"
	evidenceID := "123e4567-e89b-12d3-a456-426614174003"
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT state FROM orders WHERE id=$1 AND (buyer_id=$2 OR seller_id=$2) FOR UPDATE")).WithArgs(orderID, buyer).WillReturnRows(sqlmock.NewRows([]string{"state"}).AddRow("funded"))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO order_disputes(id,order_id,opened_by,reason,evidence_refs) VALUES($1,$2,$3,$4,$5::jsonb)")).WithArgs(sqlmock.AnyArg(), orderID, buyer, "Item not delivered and seller is unresponsive.", "[\""+evidenceID+"\"]").WillReturnResult(driver.RowsAffected(1))
	mock.ExpectExec(regexp.QuoteMeta("UPDATE orders SET state='disputed',version=version+1 WHERE id=$1 AND state=$2")).WithArgs(orderID, "funded").WillReturnResult(driver.RowsAffected(1))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO order_audit(order_id,actor_id,action,old_state,new_state) VALUES($1,$2,'dispute_opened',$3,'disputed')")).WithArgs(orderID, buyer, "funded").WillReturnResult(driver.RowsAffected(1))
	mock.ExpectCommit()
	body := `{"reason":"Item not delivered and seller is unresponsive.","evidence_refs":["` + evidenceID + `"]}`
	req := httptest.NewRequest(http.MethodPost, "/orders/"+orderID+"/disputes", strings.NewReader(body))
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), buyer))
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).OpenDispute(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("got %d: %s", rec.Code, rec.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestOpenDisputeRejectsUnauthenticatedAndInvalidEvidence(t *testing.T) {
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	req := httptest.NewRequest(http.MethodPost, "/orders/123e4567-e89b-12d3-a456-426614174000/disputes", strings.NewReader(`{"reason":"This is a sufficiently long reason.","evidence_refs":["https://evil.example"]}`))
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).OpenDispute(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("got %d, want 401", rec.Code)
	}
	req = httptest.NewRequest(http.MethodPost, "/orders/123e4567-e89b-12d3-a456-426614174000/disputes", strings.NewReader(`{"reason":"This is a sufficiently long reason.","evidence_refs":["https://evil.example"]}`))
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), "123e4567-e89b-12d3-a456-426614174002"))
	rec = httptest.NewRecorder()
	(HTTPHandler{DB: db}).OpenDispute(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("got %d, want 400", rec.Code)
	}
}
