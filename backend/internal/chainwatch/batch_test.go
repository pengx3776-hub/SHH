package chainwatch

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestCommitPaymentBatchEmpty(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	contract := make([]byte, 20)
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE chain_scan_cursors").WithArgs(int64(21), int64(1), contract, int64(10)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	if err := CommitPaymentBatch(context.Background(), db, 1, contract, 10, 20, nil, 12); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCommitPaymentBatchRollback(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	contract := make([]byte, 20)
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE chain_scan_cursors").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectRollback()
	events := []PaymentLog{{ChainID: 1, BlockNumber: 10}}
	if err := CommitPaymentBatch(context.Background(), db, 1, contract, 10, 20, events, 12); err == nil {
		t.Fatal("expected invalid payment error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestCommitPaymentBatchStaleCursor(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	mock.ExpectBegin()
	mock.ExpectExec("UPDATE chain_scan_cursors").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()
	if err := CommitPaymentBatch(context.Background(), db, 1, make([]byte, 20), 10, 20, nil, 12); err != ErrCursorConflict {
		t.Fatalf("expected cursor conflict, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
