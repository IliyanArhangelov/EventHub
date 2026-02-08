package database

import (
	"database/sql"
	_ "fmt"
)

type Service struct {
	DB *sql.DB
}

func (s *Service) Migrate() error {
	query := `
    CREATE TABLE IF NOT EXISTS users (
        id SERIAL PRIMARY KEY,
        email TEXT UNIQUE NOT NULL,
        password_hash TEXT NOT NULL,  -- <-- ТОВА ТРЯБВА ДА Е 'password_hash'
        role TEXT NOT NULL,
        created_at TIMESTAMP DEFAULT NOW()
    );

    CREATE TABLE IF NOT EXISTS locations (
        id SERIAL PRIMARY KEY,
        name TEXT NOT NULL,
        address TEXT NOT NULL,
        capacity INT NOT NULL,
        coordinates TEXT
    );

    CREATE TABLE IF NOT EXISTS events (
        id SERIAL PRIMARY KEY,
        organizer_id INT REFERENCES users(id),
        title TEXT NOT NULL,
        description TEXT,
        image_url TEXT,
        location_id INT REFERENCES locations(id),
        start_time TIMESTAMP NOT NULL,
        end_time TIMESTAMP NOT NULL,
        status TEXT NOT NULL
    );

    CREATE TABLE IF NOT EXISTS ticket_types (
        id SERIAL PRIMARY KEY,
        event_id INT REFERENCES events(id),
        name TEXT NOT NULL,
        price NUMERIC(10, 2) NOT NULL,
        quantity INT NOT NULL,
        sold_quantity INT DEFAULT 0
    );

    CREATE TABLE IF NOT EXISTS bookings (
        id SERIAL PRIMARY KEY,
        user_id INT REFERENCES users(id),
        event_id INT REFERENCES events(id),
        ticket_type_id INT REFERENCES ticket_types(id), 
        quantity INT NOT NULL,
        total_price NUMERIC(10, 2) NOT NULL,
        booking_date TIMESTAMP DEFAULT NOW(),
        status TEXT NOT NULL
    );
    
    CREATE TABLE IF NOT EXISTS reviews (
        id SERIAL PRIMARY KEY,
        user_id INT REFERENCES users(id),
        event_id INT REFERENCES events(id),
        rating INT NOT NULL CHECK (rating >= 1 AND rating <= 5),
        comment TEXT,
        created_at TIMESTAMP DEFAULT NOW()
    );
    `

	_, err := s.DB.Exec(query)
	return err
}
