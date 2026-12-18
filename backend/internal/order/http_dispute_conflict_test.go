package order

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

type postgresUniqueErr struct{}

func (postgresUniqueErr) Error() string    { return "duplicate key" }
func (postgresUniqueErr) SQLState() string { return "23505" }

func TestOpenDisputeMapsUniqueViolationToConflict(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	buyer := "123e4567-e89b-12d3-a456-426614174002"
	orderID := "123e4567-e89b-12d3-a456-426614174000"
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT state FROM orders").WithArgs(orderID, buyer).WillReturnRows(sqlmock.NewRows([]string{"state"}).AddRow("funded"))
	mock.ExpectExec("INSERT INTO order_disputes").WillReturnError(postgresUniqueErr{})
	mock.ExpectRollback()
	body := `{"reason":"Item not delivered and seller is unresponsive.","evidence_refs":[]}`
	req := httptest.NewRequest(http.MethodPost, "/orders/"+orderID+"/disputes", strings.NewReader(body))
	req = req.WithContext(WithAuthenticatedBuyer(context.Background(), buyer))
	rec := httptest.NewRecorder()
	(HTTPHandler{DB: db}).OpenDispute(rec, req)
	if rec.Code != http.StatusConflict {
		t.Fatalf("got %d, want 409: %s", rec.Code, rec.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestIsUniqueViolationOnlyMatchesPostgres23505(t *testing.T) {
	if !isUniqueViolation(postgresUniqueErr{}) {
		t.Fatal("expected unique violation")
	}
	if isUniqueViolation(errors.New("generic error")) {
		t.Fatal("generic error treated as unique violation")
	}
}
