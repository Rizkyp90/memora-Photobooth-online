// Package database opens the MySQL pool and applies migrations.
package database

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net"
	"sort"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"

	"memora/backend/internal/config"
	"memora/backend/migrations"
)

func dsn(cfg *config.Config, multiStatements bool) string {
	c := mysql.NewConfig()
	c.User = cfg.MySQLUser
	c.Passwd = cfg.MySQLPassword
	c.Net = "tcp"
	c.Addr = net.JoinHostPort(cfg.MySQLHost, cfg.MySQLPort)
	c.DBName = cfg.MySQLDatabase
	c.ParseTime = true
	c.Loc = time.UTC
	c.Collation = "utf8mb4_0900_ai_ci"
	c.MultiStatements = multiStatements
	c.ClientFoundRows = true // RowsAffected reports matched rows, so unchanged updates are not mistaken for missing rows
	c.Timeout = 5 * time.Second
	return c.FormatDSN()
}

func open(ctx context.Context, cfg *config.Config, multi bool, maxConns int) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn(cfg, multi))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(maxConns)
	db.SetMaxIdleConns(maxConns)
	db.SetConnMaxLifetime(10 * time.Minute)

	deadline := time.Now().Add(60 * time.Second)
	for {
		pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
		err = db.PingContext(pingCtx)
		cancel()
		if err == nil {
			return db, nil
		}
		if time.Now().After(deadline) || ctx.Err() != nil {
			db.Close()
			return nil, fmt.Errorf("database not reachable: %w", err)
		}
		slog.Warn("waiting for database", "error", err)
		time.Sleep(2 * time.Second)
	}
}

// Open returns the application pool. Multi statement queries are disabled.
func Open(ctx context.Context, cfg *config.Config) (*sql.DB, error) {
	return open(ctx, cfg, false, 20)
}

// Migrate applies every pending *.up.sql file in filename order. It uses a
// dedicated single connection so a MySQL advisory lock guards against two
// backend instances migrating at once.
func Migrate(ctx context.Context, cfg *config.Config) error {
	db, err := open(ctx, cfg, true, 1)
	if err != nil {
		return err
	}
	defer db.Close()

	var locked int
	if err := db.QueryRowContext(ctx, "SELECT GET_LOCK('memora_migrate', 30)").Scan(&locked); err != nil || locked != 1 {
		return fmt.Errorf("could not acquire migration lock: %v", err)
	}
	defer db.ExecContext(context.Background(), "SELECT RELEASE_LOCK('memora_migrate')")

	if _, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version VARCHAR(64) NOT NULL PRIMARY KEY,
		applied_at DATETIME(3) NOT NULL DEFAULT (UTC_TIMESTAMP(3))
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4`); err != nil {
		return err
	}

	entries, err := migrations.FS.ReadDir(".")
	if err != nil {
		return err
	}
	var names []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".up.sql") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)

	for _, name := range names {
		version := strings.TrimSuffix(name, ".up.sql")
		var exists int
		if err := db.QueryRowContext(ctx, "SELECT COUNT(*) FROM schema_migrations WHERE version = ?", version).Scan(&exists); err != nil {
			return err
		}
		if exists > 0 {
			continue
		}
		body, err := migrations.FS.ReadFile(name)
		if err != nil {
			return err
		}
		slog.Info("applying migration", "version", version)
		if _, err := db.ExecContext(ctx, string(body)); err != nil {
			return fmt.Errorf("migration %s failed: %w", version, err)
		}
		if _, err := db.ExecContext(ctx, "INSERT INTO schema_migrations (version) VALUES (?)", version); err != nil {
			return err
		}
	}
	return nil
}
