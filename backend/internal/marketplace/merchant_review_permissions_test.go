package marketplace

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

type reviewTestIdentity string

func (i reviewTestIdentity) AuthenticatedMerchantReviewIdentity(context.Context) (string, error) {
	return string(i), nil
}

func TestDatabaseMerchantReviewAuthorizer(t *testing.T) {
	for _, tc := range []struct {
		name string
		enabled bool
		missing bool
		want bool
	}{
		{"enabled", true, false, true},
		{"disabled", false, false, false},
		{"missing", false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			query := mock.ExpectQuery("SELECT enabled FROM marketplace_merchant_review_permissions").WithArgs("reviewer")
			if tc.missing {
				query.WillReturnError(sql.ErrNoRows)
			} else {
				query.WillReturnRows(sqlmock.NewRows([]string{"enabled"}).AddRow(tc.enabled))
			}
			a := DatabaseMerchantReviewAuthorizer{DB: db, Identity: reviewTestIdentity("reviewer")}
			id, err := a.AuthorizedMerchantReviewer(context.Background())
			if tc.want {
				if err != nil || id != "reviewer" {
					t.Fatalf("expected authorized reviewer, got %q, %v", id, err)
				}
			} else if err == nil || id != "" {
				t.Fatal("expected access denied")
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}
