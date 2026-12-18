package settlement

import (
    "context"
    "database/sql"
    "testing"
    sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestClaimNextRequiresDatabase(t *testing.T) {
    if _, err := ClaimNext(context.Background(), nil); err == nil { t.Fatal("expected nil database error") }
}

func TestClaimNextReturnsNoJob(t *testing.T) {
    db, mock, err := sqlmock.New()
    if err != nil { t.Fatal(err) }
    defer db.Close()
    mock.ExpectBegin()
    mock.ExpectQuery("SELECT q.id, q.order_id::text, q.action, q.attempts").WillReturnError(sql.ErrNoRows)
    mock.ExpectCommit()
    job, err := ClaimNext(context.Background(), db)
    if err != nil { t.Fatal(err) }
    if job != nil { t.Fatalf("expected no job, got %#v", job) }
    if err := mock.ExpectationsWereMet(); err != nil { t.Fatal(err) }
}

func TestMarkSubmittedRequiresValidHash(t *testing.T) {
    db, _, err := sqlmock.New()
    if err != nil { t.Fatal(err) }
    defer db.Close()
    if err := MarkSubmitted(context.Background(), db, 1, []byte{1}); err == nil { t.Fatal("expected invalid hash error") }
}
