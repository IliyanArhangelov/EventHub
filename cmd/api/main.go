package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/username/eventhub/internal/handler"
	"github.com/username/eventhub/internal/middleware"
	"github.com/username/eventhub/internal/repository"
	"github.com/username/eventhub/internal/websocket"

	_ "github.com/lib/pq"
)

func main() {
	connStr := os.Getenv("DB_DSN")
	if connStr == "" {
		connStr = "postgres://eventuser:eventpassword@localhost:5432/eventhub_db?sslmode=disable"
	}

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	userRepo := repository.NewUserRepository(db)
	eventRepo := repository.NewEventRepository(db)
	bookingRepo := repository.NewBookingRepository(db)
	reviewRepo := repository.NewReviewRepository(db)

	hub := websocket.NewHub()
	go hub.Run()

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "default-secret-key"
	}

	authHandler := &handler.AuthHandler{Repo: userRepo, Secret: secret}
	eventHandler := &handler.EventHandler{Repo: eventRepo}
	bookingHandler := &handler.BookingHandler{Repo: bookingRepo, EventRepo: eventRepo, Hub: hub}
	reviewHandler := &handler.ReviewHandler{Repo: reviewRepo}
	userHandler := &handler.UserHandler{Repo: userRepo}

	wsHandler := func(w http.ResponseWriter, r *http.Request) {
		websocket.ServeWs(hub, w, r)
	}

	mux := http.NewServeMux()

	mux.HandleFunc("POST /register", authHandler.Register)
	mux.HandleFunc("POST /login", authHandler.Login)
	mux.HandleFunc("GET /events", eventHandler.ListEvents)
	mux.HandleFunc("GET /events/detail", eventHandler.GetEventByID)
	mux.HandleFunc("GET /reviews/event", reviewHandler.GetEventReviews)
	mux.HandleFunc("/ws", wsHandler)
	mux.HandleFunc("POST /upload", handler.UploadFile)

	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", http.FileServer(http.Dir("uploads"))))

	protected := middleware.AuthMiddleware

	mux.Handle("POST /events", protected(http.HandlerFunc(eventHandler.CreateEvent), secret))
	mux.Handle("PUT /events", protected(http.HandlerFunc(eventHandler.UpdateEvent), secret))
	mux.Handle("POST /events/cancel", protected(http.HandlerFunc(eventHandler.CancelEvent), secret))
	mux.Handle("GET /organizer/events", protected(http.HandlerFunc(eventHandler.ListMyEvents), secret))

	mux.Handle("POST /bookings", protected(http.HandlerFunc(bookingHandler.Create), secret))
	mux.Handle("GET /my-bookings", protected(http.HandlerFunc(bookingHandler.List), secret))
	mux.Handle("DELETE /bookings", protected(http.HandlerFunc(bookingHandler.Cancel), secret))
	mux.Handle("GET /bookings/attendees", protected(http.HandlerFunc(bookingHandler.ListAttendees), secret))

	mux.Handle("POST /reviews/event", protected(http.HandlerFunc(reviewHandler.CreateReview), secret))

	mux.Handle("GET /admin/users", protected(http.HandlerFunc(userHandler.ListUsers), secret))
	mux.Handle("DELETE /admin/users", protected(http.HandlerFunc(userHandler.DeleteUser), secret))
	mux.Handle("GET /admin/bookings", protected(http.HandlerFunc(bookingHandler.ListAll), secret))

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("Server started on port " + port)

	handler := middleware.EnableCORS(mux)

	log.Fatal(http.ListenAndServe(":"+port, handler))
}

func initDB(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		email TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		role TEXT NOT NULL DEFAULT 'user',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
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
		organizer_id INT NOT NULL REFERENCES users(id),
		location_id INT NOT NULL REFERENCES locations(id),
		title TEXT NOT NULL,
		description TEXT,
		image_url TEXT,
		start_time TIMESTAMP NOT NULL,
		end_time TIMESTAMP NOT NULL,
		status TEXT DEFAULT 'active'
	);
	CREATE TABLE IF NOT EXISTS ticket_types (
		id SERIAL PRIMARY KEY,
		event_id INT NOT NULL REFERENCES events(id) ON DELETE CASCADE,
		name TEXT NOT NULL,
		price DECIMAL(10,2) NOT NULL,
		quantity INT NOT NULL,
		sold_quantity INT DEFAULT 0
	);
	CREATE TABLE IF NOT EXISTS bookings (
		id SERIAL PRIMARY KEY,
		user_id INT NOT NULL REFERENCES users(id),
		event_id INT NOT NULL REFERENCES events(id),
		ticket_type_id INT NOT NULL REFERENCES ticket_types(id),
		quantity INT NOT NULL,
		total_price DECIMAL(10,2) NOT NULL,
		status TEXT DEFAULT 'confirmed',
		booking_date TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	CREATE TABLE IF NOT EXISTS reviews (
		id SERIAL PRIMARY KEY,
		user_id INT NOT NULL REFERENCES users(id),
		event_id INT NOT NULL REFERENCES events(id),
		rating INT NOT NULL CHECK (rating >= 1 AND rating <= 5),
		comment TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		CONSTRAINT unique_user_event_review UNIQUE (user_id, event_id)
	);`
	_, err := db.Exec(query)
	return err
}

//5173
