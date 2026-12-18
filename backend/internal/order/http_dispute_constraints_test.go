package order

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestOpenDisputeRollsBackWhenActiveDisputeAlreadyExists(t *testing.T) {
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
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO order_disputes(id,order_id,opened_by,reason,evidence_refs) VALUES($1,$2,$3,$4,$5::jsonb)")).WithArgs(sqlmock.AnyArg(), orderID, buyer, "Item not delivered and seller is unresponsive.", "[\""+evidenceID+"\"]").WillReturnError(errors.New("unique active dispute constraint"))
	mock.ExpectRollback()
	body := `{"reason":"Item not delivered and seller is unresponsive.","evidence_refs":["` + evidenceID + `"]}`
	req := httptest.NewRequest(http.MethodPost, "/orders/"+orderID+"/disputes", strings.NewReader(body))
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), buyer))
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).OpenDispute(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("got %d, want 500", rec.Code)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestNewUUIDReturnsValidUniqueIdentifiers(t *testing.T) {
	a, err := newUUID()
	if err != nil {
		t.Fatal(err)
	}
	b, err := newUUID()
	if err != nil {
		t.Fatal(err)
	}
	if !uuidPattern.MatchString(a) || !uuidPattern.MatchString(b) {
		t.Fatalf("invalid UUIDs: %q %q", a, b)
	}
	if a == b {
		t.Fatal("UUID collision")
	}
}
