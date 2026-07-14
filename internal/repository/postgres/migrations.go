package postgres

import (
	"log/slog"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func MigrateDatabase(url string, migrations_path string) error {
	slog.Info("Migrating database...", "url", url)
	migrate, err := migrate.New(
		migrations_path,
		url,
	)
	if err != nil {
		return err
	}

	return migrate.Up()
}
