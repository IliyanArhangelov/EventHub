package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

// ЕТО ТОВА Е ВЕРНИЯТ НИЗ ОТ ТВОЯТА КОНФИГУРАЦИЯ:
const connectionString = "postgres://eventuser:eventpassword@localhost:5432/eventhub_db?sslmode=disable"

func main() {
	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Cannot connect to DB:", err)
	}

	fmt.Println("🚀 Deleting all old tables...")

	// Изтриваме старите таблици, за да махнем грешките
	query := `
		DROP TABLE IF EXISTS reviews CASCADE;
		DROP TABLE IF EXISTS bookings CASCADE;
		DROP TABLE IF EXISTS ticket_types CASCADE;
		DROP TABLE IF EXISTS events CASCADE;
		DROP TABLE IF EXISTS locations CASCADE;
		DROP TABLE IF EXISTS users CASCADE;
	`

	_, err = db.Exec(query)
	if err != nil {
		log.Fatal("Error dropping tables:", err)
	}

	fmt.Println("✅ All tables deleted successfully!")
	fmt.Println("👉 Now run: go run cmd/api/main.go")
}
