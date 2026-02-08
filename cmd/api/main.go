package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	// ⚠️ ВНИМАНИЕ: Смени 'username' с твоето име от go.mod файла!
	"github.com/username/eventhub/internal/database"
	"github.com/username/eventhub/internal/handler"
	"github.com/username/eventhub/internal/middleware"
	"github.com/username/eventhub/internal/repository"
)

func main() {
	// ---------------------------------------------------------
	// 1. Инициализация и Конфигурация
	// ---------------------------------------------------------

	// Зареждаме .env файла
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: No .env file found")
	}

	// Свързване с базата данни
	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		log.Fatal("DB_DSN environment variable is not set")
	}

	dbService, err := database.New(dsn)
	if err != nil {
		log.Fatalf("Cannot connect to database: %v", err)
	}
	defer dbService.Close()

	log.Println("✅ Connected to PostgreSQL successfully!")

	// ---------------------------------------------------------
	// 2. Миграции
	// ---------------------------------------------------------
	if err := dbService.Migrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// ---------------------------------------------------------
	// 3. Инициализация на слоевете (Repositories & Handlers)
	// ---------------------------------------------------------

	// Repositories
	userRepo := repository.NewUserRepository(dbService.DB)
	eventRepo := repository.NewEventRepository(dbService.DB)
	bookingRepo := repository.NewBookingRepository(dbService.DB)
	reviewRepo := repository.NewReviewRepository(dbService.DB)

	// Handlers
	authHandler := &handler.AuthHandler{Repo: userRepo}
	eventHandler := &handler.EventHandler{Repo: eventRepo}
	bookingHandler := &handler.BookingHandler{Repo: bookingRepo}
	reviewHandler := &handler.ReviewHandler{Repo: reviewRepo}

	// ---------------------------------------------------------
	// 4. Рутиране (Маршрути)
	// ---------------------------------------------------------
	mux := http.NewServeMux()

	// --- ПУБЛИЧНИ ПЪТИЩА ---

	// Health Check
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("EventHub API is running!"))
	})

	// Auth (Тук гърмеше React преди, сега ще се оправи заради CORS)
	mux.HandleFunc("POST /register", authHandler.Register)
	mux.HandleFunc("POST /login", authHandler.Login)

	// Events List
	mux.HandleFunc("GET /events", eventHandler.ListEvents)

	// Static Files (Снимки)
	fs := http.FileServer(http.Dir("./uploads"))
	mux.Handle("GET /uploads/", http.StripPrefix("/uploads/", fs))

	// --- ЗАЩИТЕНИ ПЪТИЩА (Изискват Token) ---

	// Upload
	mux.Handle("POST /upload", middleware.AuthMiddleware(http.HandlerFunc(handler.UploadFile)))

	// Bookings
	mux.Handle("POST /bookings", middleware.AuthMiddleware(http.HandlerFunc(bookingHandler.Create)))
	mux.Handle("GET /my-bookings", middleware.AuthMiddleware(http.HandlerFunc(bookingHandler.List)))

	// Reviews
	mux.Handle("POST /reviews/event", middleware.AuthMiddleware(http.HandlerFunc(reviewHandler.ReviewEvent)))
	mux.Handle("POST /reviews/organizer", middleware.AuthMiddleware(http.HandlerFunc(reviewHandler.ReviewOrganizer)))

	// --- ЗАЩИТЕНИ + РОЛЯ (Organizer) ---

	createEventLogic := middleware.RequireRole("organizer", eventHandler.CreateEvent)
	protectedCreateEvent := middleware.AuthMiddleware(http.HandlerFunc(createEventLogic))
	mux.Handle("POST /events", protectedCreateEvent)

	// ---------------------------------------------------------
	// 5. Стартиране на Сървъра с CORS
	// ---------------------------------------------------------

	// 🔥 ТОВА Е РЕШЕНИЕТО НА ПРОБЛЕМА ТИ:
	// Опаковаме целия mux с CORS Middleware-а
	handlerWithCORS := middleware.EnableCORS(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	serverAddress := fmt.Sprintf(":%s", port)
	log.Printf("🚀 Server starting on port %s...", port)

	// Уверяваме се, че папка uploads съществува, за да не гърми upload handler-а
	if _, err := os.Stat("uploads"); os.IsNotExist(err) {
		os.Mkdir("uploads", 0755)
	}

	// 🔥 ВНИМАНИЕ: Стартираме 'handlerWithCORS', а не 'mux'!
	if err := http.ListenAndServe(serverAddress, handlerWithCORS); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
