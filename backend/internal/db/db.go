package db

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"sust-cse-portal/internal/config"
	"sust-cse-portal/migrations"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// DB encapsulates the connection pool
type DB struct {
	Pool *pgxpool.Pool
}

// Connect establishes a high-performance connection pool with PostgreSQL using pgx
func Connect(cfg *config.Config) (*DB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dsn := cfg.DatabaseDSN()
	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("unable to parse database config: %w", err)
	}

	// Supabase Transaction Pooler (:6543) does not support binary prepared statements;
	// switching to simple protocol makes both :5432 Session and :6543 Transaction poolers work.
	if strings.Contains(dsn, ":6543") {
		poolConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	}

	// Optimize connection pooling (serverless-friendly when DatabaseURL is used)
	if cfg.DatabaseURL != "" {
		poolConfig.MaxConns = 5
		poolConfig.MinConns = 0
	} else {
		poolConfig.MaxConns = 25
		poolConfig.MinConns = 5
	}
	poolConfig.MaxConnLifetime = 1 * time.Hour
	poolConfig.MaxConnIdleTime = 15 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	// Verify database ping
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	log.Println("Successfully connected to PostgreSQL database:", cfg.DBName)
	return &DB{Pool: pool}, nil
}

// EnsureSchema runs the embedded initial schema once if the users table does not exist yet,
// and then always applies the idempotent Day 6 migration.
// This lets serverless deployments (Netlify + Supabase) self-initialize on first request.
func (db *DB) EnsureSchema(ctx context.Context) error {
	var exists bool
	if err := db.Pool.QueryRow(ctx, `SELECT to_regclass('public.users') IS NOT NULL`).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		if _, err := db.Pool.Exec(ctx, migrations.InitSchemaSQL); err != nil {
			return err
		}
		log.Println("Applied embedded initial schema to PostgreSQL")
	}
	// Day 6 tables/columns: idempotent, so this also upgrades databases created before Day 6.
	if _, err := db.Pool.Exec(ctx, migrations.Day6SQL); err != nil {
		return fmt.Errorf("applying day 6 schema: %w", err)
	}
	// Day 7 (Afif): teacher attendance + class updates.
	if _, err := db.Pool.Exec(ctx, migrations.Day7ClassroomSQL); err != nil {
		return fmt.Errorf("applying day 7 classroom schema: %w", err)
	}
	// Day 7 (Usama): lab bookings + discussion channels.
	if _, err := db.Pool.Exec(ctx, migrations.Day7LabsSQL); err != nil {
		return fmt.Errorf("applying day 7 labs schema: %w", err)
	}
	// Afif: CR approval of new student accounts.
	if _, err := db.Pool.Exec(ctx, migrations.StudentApprovalSQL); err != nil {
		return fmt.Errorf("applying student approval schema: %w", err)
	}
	// Afif: course allocation + SUST student emails.
	if _, err := db.Pool.Exec(ctx, migrations.TeachersSQL); err != nil {
		return fmt.Errorf("applying teachers schema: %w", err)
	}
	// Usama: batch CRs + CR elections.
	if _, err := db.Pool.Exec(ctx, migrations.CRElectionSQL); err != nil {
		return fmt.Errorf("applying CR election schema: %w", err)
	}
	// Afif: students removed from a course by its teacher.
	if _, err := db.Pool.Exec(ctx, migrations.CourseRemovalsSQL); err != nil {
		return fmt.Errorf("applying course removals schema: %w", err)
	}
	// Afif: real CSE 23 roll numbers no longer open with the demo password.
	if _, err := db.Pool.Exec(ctx, migrations.RealCSE23SQL); err != nil {
		return fmt.Errorf("applying real CSE 23 students: %w", err)
	}
	// Afif: published result links and students' own result notes.
	if _, err := db.Pool.Exec(ctx, migrations.PublishedResultsSQL); err != nil {
		return fmt.Errorf("applying published results schema: %w", err)
	}
	// Afif: only CSE 23; the made-up demo accounts are removed.
	if _, err := db.Pool.Exec(ctx, migrations.OnlyCSE23SQL); err != nil {
		return fmt.Errorf("removing demo accounts: %w", err)
	}
	return nil
}

// Close gracefully closes the database pool
func (db *DB) Close() {
	if db.Pool != nil {
		db.Pool.Close()
	}
}

// RunMigrations applies all .up.sql migration files in lexicographical order
func (db *DB) RunMigrations(ctx context.Context, migrationsDir string) error {
	// Create schema_migrations table if it doesn't exist
	_, err := db.Pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to ensure schema_migrations table: %w", err)
	}

	files, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}

	var upFiles []string
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".up.sql") {
			upFiles = append(upFiles, file.Name())
		}
	}
	sort.Strings(upFiles)

	for _, filename := range upFiles {
		var exists bool
		err := db.Pool.QueryRow(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)", filename).Scan(&exists)
		if err != nil {
			return fmt.Errorf("failed to check migration status for %s: %w", filename, err)
		}

		if exists {
			continue // Already applied
		}

		content, err := os.ReadFile(filepath.Join(migrationsDir, filename))
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", filename, err)
		}

		tx, err := db.Pool.Begin(ctx)
		if err != nil {
			return fmt.Errorf("failed to begin transaction for %s: %w", filename, err)
		}

		if _, err := tx.Exec(ctx, string(content)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("failed to execute migration %s: %w", filename, err)
		}

		if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", filename); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("failed to record migration %s: %w", filename, err)
		}

		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("failed to commit migration %s: %w", filename, err)
		}

		log.Printf("Applied migration: %s", filename)
	}

	return nil
}
