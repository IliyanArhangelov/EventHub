package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

func main() {
	db, err := sql.Open("postgres", "postgres://eventuser:eventpassword@localhost:5432/eventhub_db?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	var count int
	err = db.QueryRow("SELECT COUNT(*) FROM reviews").Scan(&count)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Total reviews in DB: %d\n", count)

	rows, err := db.Query("SELECT r.id, u.email, r.comment FROM reviews r JOIN users u ON r.user_id = u.id")
	if err != nil {
		log.Fatal("Join failed - maybe user_id is wrong: ", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		var email, comment string
		rows.Scan(&id, &email, &comment)
		fmt.Printf("ID: %d | User: %s | Text: %s\n", id, email, comment)
	}
}
