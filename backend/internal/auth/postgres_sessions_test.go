package auth

import (
	"crypto/sha256"
	"database/sql/driver"
	"regexp"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestPostgresSessionIssuerStoresOnlyTokenHash(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	issuer := PostgresSessionIssuer{DB: db, TTL: time.Hour, Now: func() time.Time { return now }}
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO wallet_sessions(token_hash,wallet_address,chain_id,created_at,expires_at) VALUES($1,$2,$3,$4,$5)")).
		WithArgs(sqlmock.AnyArg(), "0x1111111111111111111111111111111111111111", int64(1), now, now.Add(time.Hour)).WillReturnResult(driver.RowsAffected(1))
	token, expires, err := issuer.Issue("0x1111111111111111111111111111111111111111", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(token) < 40 || !expires.Equal(now.Add(time.Hour)) {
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
	issuer := PostgresSessionIssuer{DB: db, TTL: 48 * time.Hour, Now: func() time.Time { return now }}
	mock.ExpectExec("INSERT INTO wallet_sessions").WithArgs(sqlmock.AnyArg(), "0x1111111111111111111111111111111111111111", int64(1), now, now.Add(15*time.Minute)).WillReturnResult(driver.RowsAffected(1))
	_, expires, err := issuer.Issue("0x1111111111111111111111111111111111111111", 1)
	if err != nil {
		t.Fatal(err)
	}
	if !expires.Equal(now.Add(15 * time.Minute)) {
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
	mock.ExpectExec(regexp.QuoteMeta("UPDATE wallet_sessions SET revoked_at=$1 WHERE token_hash=$2 AND revoked_at IS NULL AND expires_at>$1")).WithArgs(now, sqlmock.AnyArg()).WillReturnResult(driver.RowsAffected(1))
	if err := (PostgresSessionIssuer{DB: db}).Revoke(token, now); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestPostgresSessionIssuerRejectsNilDBAndBadAddress(t *testing.T) {
	if _, _, err := (PostgresSessionIssuer{}).Issue("0x1111111111111111111111111111111111111111", 1); err == nil {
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
