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

	q := `
	DROP TABLE IF EXISTS reviews CASCADE;
	DROP TABLE IF EXISTS bookings CASCADE;
	DROP TABLE IF EXISTS ticket_types CASCADE;
	DROP TABLE IF EXISTS events CASCADE;
	DROP TABLE IF EXISTS locations CASCADE;
	DROP TABLE IF EXISTS users CASCADE;

	CREATE TABLE users (
		id SERIAL PRIMARY KEY,
		email TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		role TEXT NOT NULL DEFAULT 'user',
		created_at TIMESTAMP DEFAULT NOW()
	);

	CREATE TABLE locations (
		id SERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		address TEXT NOT NULL,
		capacity INT NOT NULL,
		coordinates TEXT
	);

	CREATE TABLE events (
		id SERIAL PRIMARY KEY,
		organizer_id INT REFERENCES users(id),
		location_id INT REFERENCES locations(id),
		title TEXT NOT NULL,
		description TEXT,
		image_url TEXT,
		start_time TIMESTAMP NOT NULL,
		end_time TIMESTAMP NOT NULL,
		status TEXT DEFAULT 'active'
	);

	CREATE TABLE ticket_types (
		id SERIAL PRIMARY KEY,
		event_id INT REFERENCES events(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		price DECIMAL(10,2) NOT NULL,
		quantity INT NOT NULL,
		sold_quantity INT DEFAULT 0
	);

	CREATE TABLE bookings (
		id SERIAL PRIMARY KEY,
		user_id INT REFERENCES users(id),
		event_id INT REFERENCES events(id),
		ticket_type_id INT REFERENCES ticket_types(id),
		quantity INT NOT NULL,
		total_price DECIMAL(10,2) NOT NULL,
		status TEXT DEFAULT 'confirmed',
		booking_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE reviews (
		id SERIAL PRIMARY KEY,
		user_id INT REFERENCES users(id),
		event_id INT REFERENCES events(id),
		rating INT NOT NULL CHECK (rating >= 1 AND rating <= 5),
		comment TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		CONSTRAINT unique_review UNIQUE(user_id, event_id)
	);`

	_, err = db.Exec(q)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Database repaired. Registration and reviews are now active.")
}
