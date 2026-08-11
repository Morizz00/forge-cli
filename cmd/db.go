package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/Morizz00/forge-cli/internal/envmerge"
	"github.com/Morizz00/forge-cli/internal/pgdb"
	"github.com/Morizz00/forge-cli/internal/ui"
	"github.com/spf13/cobra"
)

var dbResetForce bool

var dbCmd = &cobra.Command{
	Use:   "db",
	Short: "Manage the project database (PostgreSQL)",
}

var dbStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show migration and connection status",
	RunE:  runDbStatus,
}

var dbInspectCmd = &cobra.Command{
	Use:   "inspect",
	Short: "Inspect tables, indexes, and extensions",
	RunE:  runDbInspect,
}

var dbMigrateCmd = &cobra.Command{
	Use:   "migrate",
	Short: "Apply pending migrations",
	RunE:  runDbMigrate,
}

var dbRollbackCmd = &cobra.Command{
	Use:   "rollback",
	Short: "Roll back the last applied migration",
	RunE:  runDbRollback,
}

var dbSeedCmd = &cobra.Command{
	Use:   "seed",
	Short: "Run migrations/seed.sql (or seed.sql) against the database",
	RunE:  runDbSeed,
}

var dbResetCmd = &cobra.Command{
	Use:   "reset",
	Short: "Drop and recreate the public schema, then re-run migrations",
	RunE:  runDbReset,
}

func init() {
	dbResetCmd.Flags().BoolVar(&dbResetForce, "force", false, "skip the confirmation prompt")
	dbCmd.AddCommand(dbStatusCmd, dbInspectCmd, dbMigrateCmd, dbRollbackCmd, dbSeedCmd, dbResetCmd)
	rootCmd.AddCommand(dbCmd)
}

func requireDSN() (string, error) {
	if v, ok := envmerge.Get(projectDir, "DATABASE_URL"); ok && v != "" {
		return v, nil
	}
	return "", fmt.Errorf("DATABASE_URL is not set — add it to .env or run `forge secret set DATABASE_URL`")
}

func migrationsDir() string {
	return filepath.Join(projectDir, "migrations")
}

func runDbStatus(cmd *cobra.Command, args []string) error {
	dsn, err := requireDSN()
	if err != nil {
		return err
	}
	ctx := context.Background()
	conn, err := pgdb.Connect(ctx, dsn)
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	defer conn.Close(ctx)

	if err := pgdb.EnsureMigrationsTable(ctx, conn); err != nil {
		return err
	}
	applied, err := pgdb.AppliedVersions(ctx, conn)
	if err != nil {
		return err
	}
	migrations, err := pgdb.LoadMigrations(migrationsDir())
	if err != nil {
		fmt.Println(ui.Muted.Render("no migrations/ directory found"))
		migrations = nil
	}
	pending := 0
	for _, m := range migrations {
		if !applied[m.Version] {
			pending++
		}
	}

	dbName, _ := pgdb.CurrentDatabase(ctx, conn)
	fmt.Println(ui.Section("Database"))
	fmt.Println(ui.Row("Database", 20, dbName))
	fmt.Println(ui.Row("Applied migrations", 20, strconv.Itoa(len(applied))))
	fmt.Println(ui.Row("Pending migrations", 20, strconv.Itoa(pending)))
	state := "OK"
	if pending > 0 {
		state = "OUT OF DATE"
	}
	fmt.Println(ui.Row("Database state", 20, ui.StatusLabel(state)))
	return nil
}

func runDbInspect(cmd *cobra.Command, args []string) error {
	dsn, err := requireDSN()
	if err != nil {
		return err
	}
	ctx := context.Background()
	conn, err := pgdb.Connect(ctx, dsn)
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	defer conn.Close(ctx)

	version, _ := pgdb.ServerVersion(ctx, conn)
	dbName, _ := pgdb.CurrentDatabase(ctx, conn)
	fmt.Println(ui.Section("Database"))
	fmt.Println(ui.Row("Engine", 20, "PostgreSQL "+version))
	fmt.Println(ui.Row("Database", 20, dbName))

	tables, err := pgdb.Tables(ctx, conn)
	if err != nil {
		return err
	}
	if len(tables) > 0 {
		fmt.Println(ui.Section("Tables"))
		for _, t := range tables {
			fmt.Println(ui.Row(t.Name, 20, formatCount(t.RowEstimate)))
		}
	}

	idxCount, err := pgdb.IndexCount(ctx, conn)
	if err == nil {
		fmt.Println(ui.Section("Indexes"))
		fmt.Printf("  %d\n", idxCount)
	}

	exts, err := pgdb.Extensions(ctx, conn)
	if err == nil && len(exts) > 0 {
		fmt.Println(ui.Section("Extensions"))
		for _, e := range exts {
			fmt.Println("  " + e)
		}
	}
	return nil
}

func runDbMigrate(cmd *cobra.Command, args []string) error {
	dsn, err := requireDSN()
	if err != nil {
		return err
	}
	migrations, err := pgdb.LoadMigrations(migrationsDir())
	if err != nil {
		return fmt.Errorf("reading migrations/: %w", err)
	}
	if len(migrations) == 0 {
		fmt.Println(ui.Muted.Render("no migrations found in migrations/"))
		return nil
	}

	ctx := context.Background()
	conn, err := pgdb.Connect(ctx, dsn)
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	defer conn.Close(ctx)

	if err := pgdb.EnsureMigrationsTable(ctx, conn); err != nil {
		return err
	}
	applied, err := pgdb.AppliedVersions(ctx, conn)
	if err != nil {
		return err
	}

	ran := 0
	for _, m := range migrations {
		if applied[m.Version] {
			continue
		}
		if err := pgdb.Apply(ctx, conn, m); err != nil {
			return fmt.Errorf("applying migration %04d_%s: %w", m.Version, m.Name, err)
		}
		fmt.Println(ui.Ok.Render("applied") + ui.Muted.Render(fmt.Sprintf("  %04d_%s", m.Version, m.Name)))
		ran++
	}
	if ran == 0 {
		fmt.Println(ui.Muted.Render("already up to date"))
	}
	return nil
}

func runDbRollback(cmd *cobra.Command, args []string) error {
	dsn, err := requireDSN()
	if err != nil {
		return err
	}
	migrations, err := pgdb.LoadMigrations(migrationsDir())
	if err != nil {
		return fmt.Errorf("reading migrations/: %w", err)
	}

	ctx := context.Background()
	conn, err := pgdb.Connect(ctx, dsn)
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	defer conn.Close(ctx)

	if err := pgdb.EnsureMigrationsTable(ctx, conn); err != nil {
		return err
	}
	applied, err := pgdb.AppliedVersions(ctx, conn)
	if err != nil {
		return err
	}

	var last *pgdb.Migration
	for i := range migrations {
		if applied[migrations[i].Version] && (last == nil || migrations[i].Version > last.Version) {
			last = &migrations[i]
		}
	}
	if last == nil {
		fmt.Println(ui.Muted.Render("nothing to roll back"))
		return nil
	}
	if err := pgdb.Revert(ctx, conn, *last); err != nil {
		return fmt.Errorf("rolling back migration %04d_%s: %w", last.Version, last.Name, err)
	}
	fmt.Println(ui.Ok.Render("rolled back") + ui.Muted.Render(fmt.Sprintf("  %04d_%s", last.Version, last.Name)))
	return nil
}

func runDbSeed(cmd *cobra.Command, args []string) error {
	seedPath := filepath.Join(migrationsDir(), "seed.sql")
	if _, err := os.Stat(seedPath); err != nil {
		seedPath = filepath.Join(projectDir, "seed.sql")
		if _, err := os.Stat(seedPath); err != nil {
			return fmt.Errorf("no seed.sql found (looked in migrations/ and the project root)")
		}
	}
	dsn, err := requireDSN()
	if err != nil {
		return err
	}
	sqlBytes, err := os.ReadFile(seedPath)
	if err != nil {
		return err
	}

	ctx := context.Background()
	conn, err := pgdb.Connect(ctx, dsn)
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	defer conn.Close(ctx)

	if _, err := conn.Exec(ctx, string(sqlBytes)); err != nil {
		return fmt.Errorf("seeding: %w", err)
	}
	fmt.Println(ui.Ok.Render("seeded") + ui.Muted.Render("  "+seedPath))
	return nil
}

func runDbReset(cmd *cobra.Command, args []string) error {
	if !dbResetForce && !confirm("This drops and recreates the public schema, destroying all data. Continue? [y/N] ") {
		fmt.Println(ui.Muted.Render("cancelled"))
		return nil
	}
	dsn, err := requireDSN()
	if err != nil {
		return err
	}
	ctx := context.Background()
	conn, err := pgdb.Connect(ctx, dsn)
	if err != nil {
		return fmt.Errorf("connecting to database: %w", err)
	}
	if err := pgdb.ResetPublicSchema(ctx, conn); err != nil {
		conn.Close(ctx)
		return err
	}
	conn.Close(ctx)
	fmt.Println(ui.Ok.Render("reset") + ui.Muted.Render("  public schema recreated"))
	return runDbMigrate(cmd, args)
}

func formatCount(n int64) string {
	return strconv.FormatInt(n, 10) + " rows"
}
