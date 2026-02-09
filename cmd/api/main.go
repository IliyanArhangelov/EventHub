package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/username/eventhub/internal/handler"
	"github.com/username/eventhub/internal/middleware"
	"github.com/username/eventhub/internal/repository"
	"github.com/username/eventhub/internal/websocket"
)

func main() {
	godotenv.Load()
	db, err := sql.Open("postgres", os.Getenv("DB_DSN"))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	jwtSecret := os.Getenv("JWT_SECRET")
	hub := websocket.NewHub()
	go hub.Run()
	userRepo := &repository.UserRepository{DB: db}
	eventRepo := &repository.EventRepository{DB: db}
	bookingRepo := &repository.BookingRepository{DB: db}
	reviewRepo := &repository.ReviewRepository{DB: db}
	authHandler := &handler.AuthHandler{Repo: userRepo, Secret: jwtSecret}
	eventHandler := &handler.EventHandler{Repo: eventRepo}
	bookingHandler := &handler.BookingHandler{Repo: bookingRepo, EventRepo: eventRepo, Hub: hub}
	reviewHandler := &handler.ReviewHandler{Repo: reviewRepo}
	userHandler := &handler.UserHandler{Repo: userRepo}
	mux := http.NewServeMux()
	mux.HandleFunc("/register", authHandler.Register)
	mux.HandleFunc("/login", authHandler.Login)
	mux.HandleFunc("/events", eventHandler.ListEvents)
	mux.HandleFunc("/events/detail", eventHandler.GetEventByID)
	mux.HandleFunc("/reviews/event", reviewHandler.GetEventReviews)
	mux.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		websocket.ServeWs(hub, w, r)
	})
	protected := http.NewServeMux()
	protected.HandleFunc("/events/create", eventHandler.CreateEvent)
	protected.HandleFunc("/events/cancel", eventHandler.CancelEvent)
	protected.HandleFunc("/events/update", eventHandler.UpdateEvent)
	protected.HandleFunc("/organizer/events", eventHandler.ListMyEvents)
	protected.HandleFunc("/bookings", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			bookingHandler.Create(w, r)
		} else if r.Method == http.MethodDelete {
			bookingHandler.Cancel(w, r)
		}
	})
	protected.HandleFunc("/my-bookings", bookingHandler.List)
	protected.HandleFunc("/reviews/event/create", reviewHandler.CreateReview)
	protected.HandleFunc("/admin/users", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			userHandler.ListUsers(w, r)
		} else if r.Method == http.MethodDelete {
			userHandler.DeleteUser(w, r)
		}
	})
	protected.HandleFunc("/admin/bookings", bookingHandler.ListAll)
	mux.Handle("/", middleware.AuthMiddleware(protected, jwtSecret))
	log.Println("Server started on :8080")
	http.ListenAndServe(":8080", middleware.EnableCORS(mux))
}

func initDB(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS users (
		id SERIAL PRIMARY KEY,
		email TEXT UNIQUE NOT NULL,
		password_hash TEXT NOT NULL,
		role TEXT NOT NULL DEFAULT 'user',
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

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
