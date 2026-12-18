package chainwatch

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestReserveEscrowEvent(t *testing.T) {
	for _, tc := range []struct {
		name string
		rows int64
		fail bool
	}{
		{name: "new", rows: 1},
		{name: "duplicate", rows: 0},
		{name: "database error", fail: true},
		{name: "unexpected count", rows: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			var hash [32]byte
			hash[0] = 1
			event := EscrowEventIdentity{ChainID: 97, TransactionHash: hash}
			key, err := event.Key()
			if err != nil {
				t.Fatal(err)
			}
			mock.ExpectBegin()
			tx, err := db.Begin()
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback()
			exec := mock.ExpectExec("INSERT INTO escrow_testnet_event_reservations").WithArgs(key)
			if tc.fail {
				exec.WillReturnError(errors.New("database unavailable"))
			} else {
				exec.WillReturnResult(sqlmock.NewResult(0, tc.rows))
			}
			mock.ExpectRollback()
			got, err := ReserveEscrowEvent(context.Background(), tx, event)
			if (err != nil) != (tc.fail || tc.rows == 2) || got != (tc.rows == 1 && !tc.fail) {
				t.Fatalf("reservation = %v, error = %v", got, err)
			}
			if err := tx.Rollback(); err != nil {
				t.Fatal(err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestReserveEscrowEventRequiresTransaction(t *testing.T) {
	if got, err := ReserveEscrowEvent(context.Background(), nil, EscrowEventIdentity{}); got || err == nil {
		t.Fatal("reservation must require a transaction")
	}
}
