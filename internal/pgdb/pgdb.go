// Package pgdb is Forge's minimal PostgreSQL migration engine and
// inspector — the data layer behind `forge db`. Migrations follow the
// common golang-migrate-style convention: NNNN_name.up.sql /
// NNNN_name.down.sql pairs in a migrations directory, tracked in a
// forge_migrations table this package creates.
package pgdb

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"

	"github.com/jackc/pgx/v5"
)

type Migration struct {
	Version  int
	Name     string
	UpFile   string
	DownFile string
}

var migrationRe = regexp.MustCompile(`^(\d+)_(.+)\.(up|down)\.sql$`)

// LoadMigrations reads dir for NNNN_name.up.sql / .down.sql pairs,
// returning them sorted by version. A migration missing its .up.sql is
// still listed (Apply will error on it); this just reflects what's on disk.
func LoadMigrations(dir string) ([]Migration, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	byVersion := map[int]*Migration{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		m := migrationRe.FindStringSubmatch(e.Name())
		if m == nil {
			continue
		}
		version, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		mig, ok := byVersion[version]
		if !ok {
			mig = &Migration{Version: version, Name: m[2]}
			byVersion[version] = mig
		}
		path := filepath.Join(dir, e.Name())
		if m[3] == "up" {
			mig.UpFile = path
		} else {
			mig.DownFile = path
		}
	}

	out := make([]Migration, 0, len(byVersion))
	for _, m := range byVersion {
		out = append(out, *m)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out, nil
}

func Connect(ctx context.Context, dsn string) (*pgx.Conn, error) {
	return pgx.Connect(ctx, dsn)
}

func EnsureMigrationsTable(ctx context.Context, conn *pgx.Conn) error {
	_, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS forge_migrations (
		version    integer PRIMARY KEY,
		name       text NOT NULL,
		applied_at timestamptz NOT NULL DEFAULT now()
	)`)
	return err
}

// AppliedVersions returns the set of migration versions already recorded
// as applied.
func AppliedVersions(ctx context.Context, conn *pgx.Conn) (map[int]bool, error) {
	rows, err := conn.Query(ctx, `SELECT version FROM forge_migrations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := map[int]bool{}
	for rows.Next() {
		var v int
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		applied[v] = true
	}
	return applied, rows.Err()
}

// Apply runs m's .up.sql in a transaction and records it as applied.
func Apply(ctx context.Context, conn *pgx.Conn, m Migration) error {
	if m.UpFile == "" {
		return fmt.Errorf("migration %d (%s) has no .up.sql file", m.Version, m.Name)
	}
	sqlBytes, err := os.ReadFile(m.UpFile)
	if err != nil {
		return err
	}
	tx, err := conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO forge_migrations (version, name) VALUES ($1, $2)`, m.Version, m.Name); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// Revert runs m's .down.sql in a transaction and removes its applied record.
func Revert(ctx context.Context, conn *pgx.Conn, m Migration) error {
	if m.DownFile == "" {
		return fmt.Errorf("migration %d (%s) has no .down.sql file", m.Version, m.Name)
	}
	sqlBytes, err := os.ReadFile(m.DownFile)
	if err != nil {
		return err
	}
	tx, err := conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, string(sqlBytes)); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM forge_migrations WHERE version = $1`, m.Version); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type TableInfo struct {
	Name        string
	RowEstimate int64
}

// Tables lists user tables with pg_stat's live-row estimate — fast, and
// close enough for a status overview (unlike COUNT(*), it doesn't scan).
func Tables(ctx context.Context, conn *pgx.Conn) ([]TableInfo, error) {
	rows, err := conn.Query(ctx, `SELECT relname, n_live_tup FROM pg_stat_user_tables ORDER BY n_live_tup DESC, relname`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []TableInfo
	for rows.Next() {
		var t TableInfo
		if err := rows.Scan(&t.Name, &t.RowEstimate); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func IndexCount(ctx context.Context, conn *pgx.Conn) (int, error) {
	var n int
	err := conn.QueryRow(ctx, `SELECT count(*) FROM pg_indexes WHERE schemaname NOT IN ('pg_catalog', 'information_schema')`).Scan(&n)
	return n, err
}

func Extensions(ctx context.Context, conn *pgx.Conn) ([]string, error) {
	rows, err := conn.Query(ctx, `SELECT extname FROM pg_extension WHERE extname != 'plpgsql' ORDER BY extname`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}

func ServerVersion(ctx context.Context, conn *pgx.Conn) (string, error) {
	var v string
	err := conn.QueryRow(ctx, `SHOW server_version`).Scan(&v)
	return v, err
}

func CurrentDatabase(ctx context.Context, conn *pgx.Conn) (string, error) {
	var v string
	err := conn.QueryRow(ctx, `SELECT current_database()`).Scan(&v)
	return v, err
}

// ResetPublicSchema drops and recreates the public schema — a full wipe.
func ResetPublicSchema(ctx context.Context, conn *pgx.Conn) error {
	_, err := conn.Exec(ctx, `DROP SCHEMA public CASCADE; CREATE SCHEMA public;`)
	return err
}
