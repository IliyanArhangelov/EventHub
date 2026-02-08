package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	// ⚠️ Увери се, че пътят съвпада с твоя go.mod
	"github.com/username/eventhub/internal/domain"
	"github.com/username/eventhub/internal/repository"
)

type AuthHandler struct {
	Repo   *repository.UserRepository
	Secret string
}

// Register обработва регистрацията на нов потребител
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	// 1. Декодираме данните от React
	var req domain.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input JSON", http.StatusBadRequest)
		return
	}

	// Валидация за празни полета
	if req.Email == "" || req.Password == "" {
		http.Error(w, "Email and password are required", http.StatusBadRequest)
		return
	}

	// 2. Хешираме паролата (никога не я пазим в чист вид!)
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Server error hashing password", http.StatusInternalServerError)
		return
	}

	// Уверяваме се, че ролята е валидна (ако е празна -> user)
	role := req.Role
	if role != "admin" && role != "organizer" {
		role = "user"
	}

	// 3. Създаваме потребителския обект
	user := domain.User{
		Email:     req.Email,
		Password:  string(hashedPassword),
		Role:      role,
		CreatedAt: time.Now(),
	}

	// 4. Записваме в базата
	_, err = h.Repo.CreateUser(user)
	if err != nil {
		http.Error(w, "Registration failed! Email might be taken.", http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"msg": "User created successfully"})
}

// Login обработва входа в системата
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	// 1. Декодираме входните данни
	var req domain.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input JSON", http.StatusBadRequest)
		return
	}

	// 2. Търсим потребителя по имейл
	user, err := h.Repo.GetUserByEmail(req.Email)
	if err != nil {
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	// 3. Сравняваме паролите
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	// 4. Генерираме JWT Token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"role":    user.Role,                             // Вкарваме ролята и в самия токен
		"exp":     time.Now().Add(time.Hour * 72).Unix(), // Валиден 3 дни
	})

	tokenString, err := token.SignedString([]byte(h.Secret))
	if err != nil {
		http.Error(w, "Error generating token", http.StatusInternalServerError)
		return
	}

	// 5. Връщаме Токена И Ролята на клиента
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"token": tokenString,
		"role":  user.Role, // <--- ВАЖНО: Това трябва на React, за да скрие бутоните
	})
}
