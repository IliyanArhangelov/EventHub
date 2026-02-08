package middleware

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware проверява дали токенът е валиден
func AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Взимаме хедъра "Authorization: Bearer <token>"
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "Missing Authorization header", http.StatusUnauthorized)
			return
		}

		// 2. Махаме думата "Bearer "
		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == authHeader {
			http.Error(w, "Invalid token format", http.StatusUnauthorized)
			return
		}

		// 3. Парсваме и валидираме токена
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method")
			}
			return []byte(os.Getenv("JWT_SECRET")), nil
		})

		if err != nil || !token.Valid {
			http.Error(w, "Invalid token", http.StatusUnauthorized)
			return
		}

		// 4. Вадим данните (Claims) от токена
		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			http.Error(w, "Invalid token claims", http.StatusUnauthorized)
			return
		}

		// 5. Слагаме данните в Context-а на заявката, за да ги ползваме по-късно
		ctx := context.WithValue(r.Context(), "user_id", int64(claims["user_id"].(float64)))
		ctx = context.WithValue(ctx, "role", claims["role"].(string))

		// Продължаваме към следващия handler
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequireRole е втора защита - проверява дали ролята е правилна (напр. само "organizer")
func RequireRole(role string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userRole := r.Context().Value("role").(string)
		if userRole != role {
			http.Error(w, "Forbidden: You don't have access", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}
