package database

import (
	"database/sql"
	"errors"
	"fmt"
	"io/fs"

	"github.com/golang-migrate/migrate/v4"
	pgx "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	"github.com/parakram/aurixpay-lite/backend/migrations"
	auditmigrations "github.com/parakram/aurixpay-lite/backend/migrations/audit"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Migrate(dsn string) error {
	return migrateFS(dsn, migrations.FS)
}

func MigrateAudit(dsn string) error {
	return migrateFS(dsn, auditmigrations.FS)
}

// Dedicated connection: migrate.Close() closes the driver's *sql.DB.
func migrateFS(dsn string, files fs.FS) error {
	db, err := sql.Open("pgx/v5", dsn)
	if err != nil {
		return fmt.Errorf("database: open for migration: %w", err)
	}

	source, err := iofs.New(files, ".")
	if err != nil {
		db.Close()
		return fmt.Errorf("database: migration source: %w", err)
	}

	driver, err := pgx.WithInstance(db, &pgx.Config{})
	if err != nil {
		db.Close()
		return fmt.Errorf("database: migration driver: %w", err)
	}

	m, err := migrate.NewWithInstance("iofs", source, "postgres", driver)
	if err != nil {
		db.Close()
		return fmt.Errorf("database: migrate instance: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("database: migrate up: %w", err)
	}
	return nil
}
