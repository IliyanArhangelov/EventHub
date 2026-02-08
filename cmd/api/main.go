package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"

	// ⚠️ Смени "username" с твоето име на модула (от go.mod)
	"github.com/username/eventhub/internal/database"
	"github.com/username/eventhub/internal/handler"
	"github.com/username/eventhub/internal/middleware"
	"github.com/username/eventhub/internal/repository"
)

func main() {
	// 1. Зареждане на .env
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: No .env file found.")
	}

	dbDSN := os.Getenv("DB_DSN")
	jwtSecret := os.Getenv("JWT_SECRET")

	// Резервен вариант, ако .env липсва (за по-сигурно)
	if dbDSN == "" {
		dbDSN = "postgres://eventuser:eventpassword@localhost:5432/eventhub_db?sslmode=disable"
	}
	if jwtSecret == "" {
		jwtSecret = "supersecretkey123"
	}

	// 2. Връзка с базата
	db, err := sql.Open("postgres", dbDSN)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Cannot connect to DB:", err)
	}
	fmt.Println("✅ Connected to Database!")

	// 3. Миграция
	dbService := &database.Service{DB: db}
	if err := dbService.Migrate(); err != nil {
		log.Fatal("Migration failed:", err)
	}

	// 4. Инициализация (Repositories & Handlers)
	userRepo := repository.NewUserRepository(db)
	eventRepo := repository.NewEventRepository(db)
	bookingRepo := repository.NewBookingRepository(db)

	authHandler := &handler.AuthHandler{Repo: userRepo, Secret: jwtSecret}
	eventHandler := &handler.EventHandler{Repo: eventRepo}
	bookingHandler := &handler.BookingHandler{Repo: bookingRepo}

	// 5. РУТИРАНЕ (Маршрути)
	mux := http.NewServeMux()

	// --- Auth ---
	mux.HandleFunc("POST /register", authHandler.Register)
	mux.HandleFunc("POST /login", authHandler.Login)

	// --- Events ---
	// GET е публичен (всеки вижда събитията)
	mux.HandleFunc("GET /events", eventHandler.ListEvents)

	// 🔴 ТОВА ЛИПСВАШЕ ИЛИ БЕШЕ ГРЕШНО:
	// POST е защитен (само логнати потребители)
	mux.Handle("POST /events", middleware.AuthMiddleware(http.HandlerFunc(eventHandler.CreateEvent), jwtSecret))

	// --- Bookings ---
	mux.Handle("POST /bookings", middleware.AuthMiddleware(http.HandlerFunc(bookingHandler.Create), jwtSecret))
	mux.Handle("GET /my-bookings", middleware.AuthMiddleware(http.HandlerFunc(bookingHandler.List), jwtSecret))

	// 6. Старт на сървъра
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	fmt.Printf("🚀 Server running on port %s\n", port)

	// Овиваме в CORS, за да работи с React
	if err := http.ListenAndServe(":"+port, enableCORS(mux)); err != nil {
		log.Fatal(err)
	}
}

// CORS Middleware (За да си говорят React и Go)
func enableCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "http://localhost:5173") // React порт
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}
