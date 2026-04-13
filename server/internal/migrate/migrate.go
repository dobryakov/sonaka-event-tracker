package migrate

import (
	"fmt"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"

	"sonaka/event-tracker/server/internal/config"
)

// Up applies all pending migrations from migrationsDir using databaseURL (golang-migrate mysql URL).
func Up(migrationsDir, databaseURL string) error {
	abs, err := filepath.Abs(migrationsDir)
	if err != nil {
		return fmt.Errorf("migrations path: %w", err)
	}
	src := fmt.Sprintf("file://%s", filepath.ToSlash(abs))
	m, err := migrate.New(src, databaseURL)
	if err != nil {
		return fmt.Errorf("migrate new: %w", err)
	}
	defer m.Close()
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("migrate up: %w", err)
	}
	return nil
}

// UpFromConfig applies migrations using paths from cfg.
func UpFromConfig(cfg config.Config) error {
	u, err := cfg.MigrateDatabaseURL()
	if err != nil {
		return err
	}
	return Up(cfg.MigrationsDir, u)
}
