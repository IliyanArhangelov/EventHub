package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"

	"github.com/username/eventhub/internal/domain"
	"github.com/username/eventhub/internal/repository"
)

type AuthHandler struct {
	Repo   *repository.UserRepository
	Secret string
}

// Register ползва RegisterRequest
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	// 1. Декодираме ВХОДНИТЕ данни (Request DTO)
	var req domain.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input JSON", http.StatusBadRequest)
		return
	}

	// 2. Хешираме паролата от заявката
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "Server error hashing password", http.StatusInternalServerError)
		return
	}

	// 3. Създаваме ENTITY за базата данни
	user := domain.User{
		Email:     req.Email,
		Password:  string(hashedPassword), // Записваме хеша
		Role:      req.Role,
		CreatedAt: time.Now(),
	}

	// 4. Записваме в базата (ОПРАВЕНО: handling 2 return values)
	// CreateUser връща (id, error). ID-то не ни трябва тук, затова "_"
	_, err = h.Repo.CreateUser(user)
	if err != nil {
		// --- ДОБАВИ ТОВА ---
		fmt.Println("❌ CRITICAL DB ERROR:", err)
		// -------------------

		http.Error(w, "Registration failed! Email might be taken.", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"msg": "User created successfully"})
}

// Login ползва LoginRequest
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	// 1. Декодираме ВХОДНИТЕ данни
	var req domain.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid input JSON", http.StatusBadRequest)
		return
	}

	// 2. Търсим потребителя в базата (връща domain.User)
	user, err := h.Repo.GetUserByEmail(req.Email)
	if err != nil {
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	// 3. Сравняваме паролите
	// user.Password е хешът от базата, req.Password е паролата от входа
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	// 4. Генерираме Токен
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"role":    user.Role,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	})

	tokenString, err := token.SignedString([]byte(h.Secret))
	if err != nil {
		http.Error(w, "Could not generate token", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(domain.AuthResponse{
		Token: tokenString,
		Msg:   "Login successful",
	})
}
