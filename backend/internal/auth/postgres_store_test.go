package auth

import (
	"database/sql/driver"
	"regexp"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestPostgresChallengeStoreSave(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	c := Challenge{Domain: "example.com", URI: "https://example.com/login", Address: "0x1111111111111111111111111111111111111111", ChainID: 1, Nonce: "0123456789abcdef0123456789abcdef0123456789abcdef", IssuedAt: now, ExpiresAt: now.Add(5 * time.Minute)}
	mock.ExpectExec(regexp.QuoteMeta("INSERT INTO auth_challenges(nonce,domain,uri,address,chain_id,issued_at,expires_at) VALUES($1,$2,$3,$4,$5,$6,$7)")).
		WithArgs(c.Nonce, c.Domain, c.URI, c.Address, c.ChainID, c.IssuedAt, c.ExpiresAt).WillReturnResult(driver.RowsAffected(1))
	if err := (PostgresChallengeStore{DB: db}).Save(c); err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestPostgresChallengeStoreConsumeUsesAtomicConditionalDelete(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	nonce := "0123456789abcdef0123456789abcdef0123456789abcdef"
	query := regexp.MustCompile(`(?s)DELETE FROM auth_challenges.*RETURNING domain,uri,address,chain_id,nonce,issued_at,expires_at`)
	mock.ExpectQuery(query.String()).WithArgs(nonce, "example.com", "https://example.com/login", "0x1111111111111111111111111111111111111111", int64(1), now).
		WillReturnRows(sqlmock.NewRows([]string{"domain", "uri", "address", "chain_id", "nonce", "issued_at", "expires_at"}).
			AddRow("example.com", "https://example.com/login", "0x1111111111111111111111111111111111111111", int64(1), nonce, now, now.Add(5*time.Minute)))
	got, err := (PostgresChallengeStore{DB: db}).Consume(nonce, "example.com", "https://example.com/login", "0x1111111111111111111111111111111111111111", 1, now)
	if err != nil {
		t.Fatalf("Consume failed: %v", err)
	}
	if got.Nonce != nonce || got.ChainID != 1 {
		t.Fatalf("unexpected challenge: %#v", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestPostgresChallengeStoreConsumeRejectsMissingOrExpired(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	nonce := "0123456789abcdef0123456789abcdef0123456789abcdef"
	mock.ExpectQuery(`(?s)DELETE FROM auth_challenges.*RETURNING`).WithArgs(nonce, "example.com", "https://example.com/login", "0x1111111111111111111111111111111111111111", int64(1), now).
		WillReturnRows(sqlmock.NewRows([]string{"domain", "uri", "address", "chain_id", "nonce", "issued_at", "expires_at"}))
	_, err = (PostgresChallengeStore{DB: db}).Consume(nonce, "example.com", "https://example.com/login", "0x1111111111111111111111111111111111111111", 1, now)
	if err == nil {
		t.Fatal("missing/expired challenge accepted")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestPostgresChallengeStoreRejectsNilDatabase(t *testing.T) {
	store := PostgresChallengeStore{}
	if err := store.Save(Challenge{}); err == nil {
		t.Fatal("Save accepted nil DB")
	}
	if _, err := store.Consume("", "", "", "", 0, time.Now()); err == nil {
		t.Fatal("Consume accepted nil DB")
	}
}
