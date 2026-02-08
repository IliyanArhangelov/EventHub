package repository

import (
	"database/sql"
	"fmt"

	"github.com/username/eventhub/internal/domain" // Смени username с твоя!
)

type UserRepository struct {
	DB *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{DB: db}
}

// CreateUser записва нов потребител
func (r *UserRepository) CreateUser(u domain.User) (int64, error) {
	query := `INSERT INTO users (email, password_hash, role) 
	          VALUES ($1, $2, $3) RETURNING id`

	var id int64
	err := r.DB.QueryRow(query, u.Email, u.PasswordHash, u.Role).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("failed to insert user: %w", err)
	}
	return id, nil
}

// GetUserByEmail намира потребител по имейл (за логин)
func (r *UserRepository) GetUserByEmail(email string) (*domain.User, error) {
	query := `SELECT id, email, password_hash, role, created_at FROM users WHERE email = $1`

	row := r.DB.QueryRow(query, email)

	var u domain.User
	err := row.Scan(&u.ID, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Няма такъв потребител
		}
		return nil, err
	}
	return &u, nil
}
