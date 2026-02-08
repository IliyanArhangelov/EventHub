package database

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // Регистрираме драйвера
)

// Service е структурата, която ще ползваме в целия проект за достъп до базата
type Service struct {
	DB *sql.DB
}

// New създава връзката
func New(connectionString string) (*Service, error) {
	db, err := sql.Open("pgx", connectionString)
	if err != nil {
		return nil, err
	}

	// Настройки за производителност
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Тест дали базата наистина отговаря (Ping)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("database unreachable: %w", err)
	}

	return &Service{DB: db}, nil
}

// Close затваря връзката (ще се ползва при спиране на сървъра)
func (s *Service) Close() error {
	return s.DB.Close()
}
