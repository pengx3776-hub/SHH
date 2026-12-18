package migrations

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"embed"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
)

//go:embed sql/*.sql
var embeddedMigrations embed.FS

// Runner applies ordered SQL migrations and records immutable content hashes.
type Runner struct { DB *sql.DB; FS fs.FS; Dir string }

func (r Runner) Apply(ctx context.Context) error {
	if r.DB == nil { return fmt.Errorf("migration database is nil") }
	filesys := r.FS
	if filesys == nil { return fmt.Errorf("migration filesystem is nil") }
	dir := r.Dir
	if dir == "" { dir = "sql" }
	if _, err := r.DB.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY, checksum char(64) NOT NULL, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil { return fmt.Errorf("create migration ledger: %w", err) }
	entries, err := fs.ReadDir(filesys, dir); if err != nil { return fmt.Errorf("read migrations: %w", err) }
	names := make([]string, 0, len(entries))
	for _, e := range entries { if !e.IsDir() && strings.HasSuffix(e.Name(), ".sql") { names = append(names, e.Name()) } }
	sort.Strings(names)
	for _, name := range names {
		filename := path.Join(dir, name)
		src, err := fs.ReadFile(filesys, filename); if err != nil { return fmt.Errorf("read %s: %w", name, err) }
		sum := sha256.Sum256(src); checksum := hex.EncodeToString(sum[:])
		var recorded string
		err = r.DB.QueryRowContext(ctx, `SELECT checksum FROM schema_migrations WHERE name=$1`, name).Scan(&recorded)
		if err == nil { if recorded != checksum { return fmt.Errorf("migration %s checksum changed", name) }; continue }
		if err != sql.ErrNoRows { return fmt.Errorf("check migration %s: %w", name, err) }
		tx, err := r.DB.BeginTx(ctx, nil); if err != nil { return fmt.Errorf("begin %s: %w", name, err) }
		migrationSQL := strings.TrimSpace(string(src))
		if strings.HasPrefix(strings.ToUpper(migrationSQL), "BEGIN;") {
			migrationSQL = strings.TrimSpace(migrationSQL[len("BEGIN;"):])
			upper := strings.ToUpper(migrationSQL)
			if idx := strings.LastIndex(upper, "COMMIT;"); idx >= 0 { migrationSQL = strings.TrimSpace(migrationSQL[:idx]) }
		}
		if _, err = tx.ExecContext(ctx, migrationSQL); err != nil { _ = tx.Rollback(); return fmt.Errorf("execute %s: %w", name, err) }
		if _, err = tx.ExecContext(ctx, `INSERT INTO schema_migrations(name,checksum) VALUES($1,$2)`, name, checksum); err != nil { _ = tx.Rollback(); return fmt.Errorf("record %s: %w", name, err) }
		if err = tx.Commit(); err != nil { return fmt.Errorf("commit %s: %w", name, err) }
	}
	return nil
}
