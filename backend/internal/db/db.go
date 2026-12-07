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

// DB: connection pool rakhe
type DB struct {
	Pool *pgxpool.Pool
}

// Connect: pgx diye PostgreSQL er connection pool banay
func Connect(cfg *config.Config) (*DB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dsn := cfg.DatabaseDSN()
	poolConfig, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("unable to parse database config: %w", err)
	}

	// Supabase Transaction Pooler (:6543) binary prepared statement support kore na;
	// simple protocol e gele :5432 Session ar :6543 Transaction duita pooler i chole.
	if strings.Contains(dsn, ":6543") {
		poolConfig.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	}

	// connection pool er setting (DatabaseURL thakle serverless er upojogi)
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

	// database ping kore dekhi
	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	log.Println("Successfully connected to PostgreSQL database:", cfg.DBName)
	return &DB{Pool: pool}, nil
}

// EnsureSchema: users table na thakle shuru r schema ekbar chalay,
// tarpor sob shomoy migration gula chalay (IF NOT EXISTS, tai safe).
// er karone serverless (Netlify + Supabase) prothom request e nije nije ready hoy.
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
	// Day 6 er table/column: IF NOT EXISTS, tai Day 6 er ager database o upgrade hoy.
	if _, err := db.Pool.Exec(ctx, migrations.Day6SQL); err != nil {
		return fmt.Errorf("applying day 6 schema: %w", err)
	}
	// Day 7 (Afif): teacher er attendance + class update.
	if _, err := db.Pool.Exec(ctx, migrations.Day7ClassroomSQL); err != nil {
		return fmt.Errorf("applying day 7 classroom schema: %w", err)
	}
	// Day 7 (Usama): lab booking + discussion channel.
	if _, err := db.Pool.Exec(ctx, migrations.Day7LabsSQL); err != nil {
		return fmt.Errorf("applying day 7 labs schema: %w", err)
	}
	// Afif: notun student account er CR approval.
	if _, err := db.Pool.Exec(ctx, migrations.StudentApprovalSQL); err != nil {
		return fmt.Errorf("applying student approval schema: %w", err)
	}
	// Afif: course allocation + SUST student email.
	if _, err := db.Pool.Exec(ctx, migrations.TeachersSQL); err != nil {
		return fmt.Errorf("applying teachers schema: %w", err)
	}
	// Usama: batch er CR + CR election.
	if _, err := db.Pool.Exec(ctx, migrations.CRElectionSQL); err != nil {
		return fmt.Errorf("applying CR election schema: %w", err)
	}
	// Afif: teacher course theke je student soraise.
	if _, err := db.Pool.Exec(ctx, migrations.CourseRemovalsSQL); err != nil {
		return fmt.Errorf("applying course removals schema: %w", err)
	}
	// Afif: asol CSE 23 roll number e r demo password chole na.
	if _, err := db.Pool.Exec(ctx, migrations.RealCSE23SQL); err != nil {
		return fmt.Errorf("applying real CSE 23 students: %w", err)
	}
	// Afif: result link ar student der nijer result note.
	if _, err := db.Pool.Exec(ctx, migrations.PublishedResultsSQL); err != nil {
		return fmt.Errorf("applying published results schema: %w", err)
	}
	// Afif: shudhu CSE 23; banano demo account muche fela.
	if _, err := db.Pool.Exec(ctx, migrations.OnlyCSE23SQL); err != nil {
		return fmt.Errorf("removing demo accounts: %w", err)
	}
	return nil
}

// Close: database pool thik moto bondho kore
func (db *DB) Close() {
	if db.Pool != nil {
		db.Pool.Close()
	}
}

// RunMigrations: sob .up.sql migration file nam er order e chalay
func (db *DB) RunMigrations(ctx context.Context, migrationsDir string) error {
	// schema_migrations table na thakle banai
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
			continue // age i chalano hoise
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
