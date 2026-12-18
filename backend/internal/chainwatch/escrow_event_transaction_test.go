package chainwatch

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestApplyEscrowEventTransaction(t *testing.T) {
	for _, tc := range []struct {
		name string
		rows int64
		reserveFail, transitionFail, commitFail bool
	}{
		{name: "success", rows: 1},
		{name: "duplicate"},
		{name: "reservation failure", reserveFail: true},
		{name: "order failure", rows: 1, transitionFail: true},
		{name: "commit failure", rows: 1, commitFail: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil { t.Fatal(err) }
			defer db.Close()
			var hash [32]byte
			hash[0] = 1
			event := EscrowEventIdentity{ChainID: 97, TransactionHash: hash}
			key, err := event.Key()
			if err != nil { t.Fatal(err) }
			mock.ExpectBegin()
			exec := mock.ExpectExec("INSERT INTO escrow_testnet_event_reservations").WithArgs(key)
			if tc.reserveFail {
				exec.WillReturnError(errors.New("reservation failed"))
			} else {
				exec.WillReturnResult(sqlmock.NewResult(0, tc.rows))
			}
			if tc.reserveFail || tc.rows == 0 || tc.transitionFail {
				mock.ExpectRollback()
			} else if tc.commitFail {
				mock.ExpectCommit().WillReturnError(errors.New("commit failed"))
			} else {
				mock.ExpectCommit()
			}
			calls := 0
			got, err := ApplyEscrowEvent(context.Background(), db, event, func(ctx context.Context, tx *sql.Tx) error {
				calls++
				if tx == nil { t.Fatal("missing transaction") }
				if tc.transitionFail { return errors.New("order transition failed") }
				return nil
			})
			wantErr := tc.reserveFail || tc.transitionFail || tc.commitFail
			wantCalls := 0
			if !tc.reserveFail && tc.rows == 1 { wantCalls = 1 }
			if got != (!wantErr && tc.rows == 1) || (err != nil) != wantErr || calls != wantCalls {
				t.Fatalf("applied=%v err=%v calls=%d", got, err, calls)
			}
			if err := mock.ExpectationsWereMet(); err != nil { t.Fatal(err) }
		})
	}
}
