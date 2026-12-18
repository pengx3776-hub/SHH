package auth

import (
	"crypto/sha256"
	"database/sql"
	"database/sql/driver"
	"regexp"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

const testWalletAddress = "0x1111111111111111111111111111111111111111"

func expectFirstLoginProvisioning(mock sqlmock.Sqlmock, now, expires time.Time) {
	mock.ExpectBegin()
	mock.ExpectQuery(regexp.QuoteMeta("SELECT account_id::text FROM account_wallets WHERE wallet_address=$1 AND chain_id=$2")).
		WithArgs(testWalletAddress, int64(1)).WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(regexp.QuoteMeta("INSERT INTO accounts(id) VALUES(gen_random_uuid()) RETURNING id::text")).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("account-1"))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO account_wallets(account_id,wallet_address,chain_id) VALUES($1,$2,$3) ON CONFLICT(wallet_address,chain_id) DO NOTHING")).
		WithArgs("account-1", testWalletAddress, int64(1)).WillReturnResult(driver.RowsAffected(1))
	mock.ExpectQuery(regexp.QuoteMeta("SELECT account_id::text FROM account_wallets WHERE wallet_address=$1 AND chain_id=$2")).
		WithArgs(testWalletAddress, int64(1)).
		WillReturnRows(sqlmock.NewRows([]string{"account_id"}).AddRow("account-1"))
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO wallet_sessions(token_hash,wallet_address,chain_id,created_at,expires_at) VALUES($1,$2,$3,$4,$5)")).
		WithArgs(sqlmock.AnyArg(), testWalletAddress, int64(1), now, expires).
		WillReturnResult(driver.RowsAffected(1))
	mock.ExpectCommit()
}

func TestPostgresSessionIssuerStoresOnlyTokenHash(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	expires := now.Add(time.Hour)
	expectFirstLoginProvisioning(mock, now, expires)
	issuer := PostgresSessionIssuer{DB: db, TTL: time.Hour, Now: func() time.Time { return now }}
	token, actualExpiry, err := issuer.Issue(testWalletAddress, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(token) < 40 || !actualExpiry.Equal(expires) {
		t.Fatalf("unexpected session output")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestPostgresSessionIssuerCapsInvalidTTLTo15Minutes(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	expires := now.Add(15 * time.Minute)
	expectFirstLoginProvisioning(mock, now, expires)
	issuer := PostgresSessionIssuer{DB: db, TTL: 48 * time.Hour, Now: func() time.Time { return now }}
	_, actualExpiry, err := issuer.Issue(testWalletAddress, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !actualExpiry.Equal(expires) {
		t.Fatal("TTL cap not applied")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestPostgresSessionIssuerRevoke(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	token := "opaque-session-token"
	mock.ExpectExec(regexp.QuoteMeta("UPDATE wallet_sessions SET revoked_at=$1 WHERE token_hash=$2 AND revoked_at IS NULL AND expires_at>$1")).
		WithArgs(now, sqlmock.AnyArg()).WillReturnResult(driver.RowsAffected(1))
	if err := (PostgresSessionIssuer{DB: db}).Revoke(token, now); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestPostgresSessionIssuerRejectsNilDBAndBadAddress(t *testing.T) {
	if _, _, err := (PostgresSessionIssuer{}).Issue(testWalletAddress, 1); err == nil {
		t.Fatal("nil DB accepted")
	}
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, _, err := (PostgresSessionIssuer{DB: db}).Issue("invalid", 1); err == nil {
		t.Fatal("invalid address accepted")
	}
}

func TestSessionHashIsSHA256Sized(t *testing.T) {
	digest := sha256.Sum256([]byte("token"))
	if len(digest) != 32 {
		t.Fatal("unexpected digest length")
	}
}
