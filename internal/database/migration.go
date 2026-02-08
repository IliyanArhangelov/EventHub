package database

import (
	"embed"
	"fmt"
	"log"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// Migrate изпълнява SQL заявките от файла
func (s *Service) Migrate() error {
	log.Println("🔄 Running database migrations...")

	// Четем файла от вградената файлова система
	sqlBytes, err := migrationFS.ReadFile("migrations/001_schema.sql")
	if err != nil {
		return fmt.Errorf("could not read migration file: %w", err)
	}

	// Изпълняваме SQL кода
	if _, err := s.DB.Exec(string(sqlBytes)); err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}

	log.Println("✅ Database migrations completed successfully!")
	return nil
}
