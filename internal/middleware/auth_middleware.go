package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware проверява дали потребителят има валиден токен.
func AuthMiddleware(next http.Handler, secretKey string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Взимаме Authorization хедъра
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Unauthorized: Missing token", http.StatusUnauthorized)
			return
		}

		// 2. Махаме "Bearer " отпред, за да остане само токенът
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			http.Error(w, "Unauthorized: Invalid token format", http.StatusUnauthorized)
			return
		}

		// 3. Парсваме и валидираме токена
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Проверка дали методът за подписване е правилен (HMAC)
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, http.ErrAbortHandler
			}
			return []byte(secretKey), nil
		})

		if err != nil || !token.Valid {
			http.Error(w, "Unauthorized: Invalid token", http.StatusUnauthorized)
			return
		}

		// 4. Взимаме данните (Claims) от токена
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "Unauthorized: Invalid claims", http.StatusUnauthorized)
			return
		}

		// Взимаме User ID (JSON числата са float64)
		userIDFloat, ok := claims["user_id"].(float64)
		if !ok {
			http.Error(w, "Unauthorized: Invalid user ID in token", http.StatusUnauthorized)
			return
		}

		// --- ВЗИМАНЕ НА РОЛЯТА ---
		// Ако няма роля в токена, приемаме, че е обикновен 'user'
		role, ok := claims["role"].(string)
		if !ok {
			role = "user"
		}
		// -------------------------

		// 5. Слагаме ID-то и Ролята в контекста на заявката
		ctx := context.WithValue(r.Context(), "user_id", int64(userIDFloat))
		ctx = context.WithValue(ctx, "role", role) // <--- Вече имаме и ролята

		// Продължаваме към следващия хендлър с новия контекст
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
