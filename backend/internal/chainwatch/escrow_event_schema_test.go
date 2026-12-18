package chainwatch

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestInitializeEscrowEventSchema(t *testing.T) {
	for _, tc := range []struct {
		name string
		chain uint64
		beginFail, execFail, commitFail bool
	}{
		{name: "success", chain: 97},
		{name: "mainnet rejected", chain: 56},
		{name: "begin failure", chain: 97, beginFail: true},
		{name: "schema failure", chain: 97, execFail: true},
		{name: "commit failure", chain: 97, commitFail: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			failure := errors.New("database failure")
			if tc.chain == 97 {
				begin := mock.ExpectBegin()
				if tc.beginFail {
					begin.WillReturnError(failure)
				} else {
					exec := mock.ExpectExec("CREATE TABLE IF NOT EXISTS escrow_testnet_event_reservations")
					if tc.execFail {
						exec.WillReturnError(failure)
						mock.ExpectRollback()
					} else {
						exec.WillReturnResult(sqlmock.NewResult(0, 0))
						commit := mock.ExpectCommit()
						if tc.commitFail {
							commit.WillReturnError(failure)
						}
					}
				}
			}
			err = InitializeEscrowEventSchema(context.Background(), db, tc.chain)
			wantErr := tc.chain != 97 || tc.beginFail || tc.execFail || tc.commitFail
			if (err != nil) != wantErr {
				t.Fatalf("error = %v, want error = %v", err, wantErr)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
	if err := InitializeEscrowEventSchema(context.Background(), nil, 97); err == nil {
		t.Fatal("nil database accepted")
	}
}
