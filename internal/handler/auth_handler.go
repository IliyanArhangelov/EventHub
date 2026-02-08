package handler

import (
	"encoding/json"
	"net/http"

	"github.com/username/eventhub/internal/auth" // Смени username!
	"github.com/username/eventhub/internal/domain"
	"github.com/username/eventhub/internal/repository"
)

type AuthHandler struct {
	Repo *repository.UserRepository
}

// Register обработва POST /register
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req domain.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// 1. Хеширане на паролата
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}

	// 2. Създаване на User обект
	user := domain.User{
		Email:        req.Email,
		PasswordHash: hash,
		Role:         req.Role, // Тук може да добавиш валидация (user/organizer)
	}

	// 3. Запис в базата
	id, err := h.Repo.CreateUser(user)
	if err != nil {
		http.Error(w, "Could not create user (email might act)", http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]any{"msg": "User created", "id": id})
}

// Login обработва POST /login
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req domain.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}

	// 1. Търсене на потребителя
	user, err := h.Repo.GetUserByEmail(req.Email)
	if err != nil {
		http.Error(w, "Server error", http.StatusInternalServerError)
		return
	}
	if user == nil {
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	// 2. Проверка на паролата
	if !auth.CheckPasswordHash(req.Password, user.PasswordHash) {
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	// 3. Генериране на токен
	token, err := auth.GenerateToken(user.ID, user.Role)
	if err != nil {
		http.Error(w, "Could not generate token", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(domain.AuthResponse{Token: token})
}
