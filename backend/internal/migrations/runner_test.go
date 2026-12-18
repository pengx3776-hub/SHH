package migrations

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestApplyRequiresDatabase(t *testing.T) {
	err := (Runner{}).Apply(context.Background())
	if err == nil { t.Fatal("expected nil database error") }
}

func TestApplyDefaultsToEmbeddedFilesystem(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil { t.Fatal(err) }
	defer db.Close()
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS schema_migrations").WillReturnResult(sqlmock.NewResult(0, 0))
	err = (Runner{DB: db}).Apply(context.Background())
	if err == nil || !strings.Contains(err.Error(), "check migration 001_orders.sql") {
		t.Fatalf("expected embedded migration lookup, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil { t.Fatal(err) }
}

func TestApplyRejectsChangedAppliedMigration(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil { t.Fatal(err) }
	defer db.Close()
	mock.ExpectExec("CREATE TABLE IF NOT EXISTS schema_migrations").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectQuery("SELECT checksum FROM schema_migrations WHERE name=\\$1").WithArgs("001_test.sql").WillReturnRows(sqlmock.NewRows([]string{"checksum"}).AddRow("not-the-current-checksum"))
	fsys := fstest.MapFS{"migrations/001_test.sql": &fstest.MapFile{Data: []byte("SELECT 1;")}}
	err = (Runner{DB: db, FS: fsys, Dir: "migrations"}).Apply(context.Background())
	if err == nil { t.Fatal("expected checksum drift error") }
	if err := mock.ExpectationsWereMet(); err != nil { t.Fatal(err) }
}
