package domain

import "time"

// User отговаря точно на SQL таблицата 'users'
type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // "-" означава: не връщай това поле в JSON отговора!
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
}

// RegisterRequest е това, което очакваме потребителят да прати при регистрация
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"` // 'user' или 'organizer'
}

// LoginRequest е за вход в системата
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthResponse връщаме при успешен логин
type AuthResponse struct {
	Token string `json:"token"`
}
