package postgres

import (
	"errors"
	"log/slog"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func MigrateDatabase(url string) error {
	migrationDir := os.Getenv("MIGRATION_DIR")

	if migrationDir == "" {
		return errors.New("Erro ao recuperar configs das migrations")
	}

	slog.Info("Migrating database...", "url", url)
	migrate, err := migrate.New(
		migrationDir,
		url,
	)
	if err != nil {
		return err
	}

	return migrate.Up()
}
