package domain

import "time"

// 1. DATABASE ENTITY (Това се пази в базата)
type User struct {
	ID    int64  `json:"id"`
	Email string `json:"email"`
	// Тук пазим ХЕША, не паролата. json:"-" означава "никога не го връщай на React"
	Password  string    `json:"-"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

// 2. DTOs (Data Transfer Objects) - Това идва от React

// RegisterRequest: Какво ни трябва за регистрация?
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"` // Тук е чистата парола (123456)
	Role     string `json:"role"`
}

// LoginRequest: Какво ни трябва за вход?
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthResponse: Какво връщаме при успех?
type AuthResponse struct {
	Token string `json:"token"`
	Msg   string `json:"msg"`
}
