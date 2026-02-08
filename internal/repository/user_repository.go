package repository

import (
	"database/sql"
	"fmt"

	// ⚠️ Увери се, че пътят тук е верен (виж go.mod)
	"github.com/username/eventhub/internal/domain"
)

type UserRepository struct {
	DB *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{DB: db}
}

// CreateUser записва потребителя в базата
func (r *UserRepository) CreateUser(u domain.User) (int64, error) {
	// В базата колоната се казва 'password_hash',
	// но в Go структурата (domain.User) полето е 'Password'.
	query := `
		INSERT INTO users (email, password_hash, role, created_at) 
		VALUES ($1, $2, $3, $4)
		RETURNING id`

	var id int64
	// ТУК БЕШЕ ГРЕШКАТА: смени u.PasswordHash с u.Password
	err := r.DB.QueryRow(query, u.Email, u.Password, u.Role, u.CreatedAt).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf("error creating user: %w", err)
	}
	return id, nil
}

// GetUserByEmail намира потребител по имейл
func (r *UserRepository) GetUserByEmail(email string) (*domain.User, error) {
	query := `
		SELECT id, email, password_hash, role, created_at 
		FROM users 
		WHERE email = $1`

	var u domain.User
	// ТУК БЕШЕ ГРЕШКАТА: смени &u.PasswordHash с &u.Password
	err := r.DB.QueryRow(query, email).Scan(&u.ID, &u.Email, &u.Password, &u.Role, &u.CreatedAt)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("error fetching user: %w", err)
	}

	return &u, nil
}
func (r *UserRepository) GetAllUsers() ([]domain.User, error) {
	query := `SELECT id, email, role, created_at FROM users`
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []domain.User
	for rows.Next() {
		var u domain.User
		err := rows.Scan(&u.ID, &u.Email, &u.Role, &u.CreatedAt)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (r *UserRepository) DeleteUser(id int64) error {
	_, err := r.DB.Exec(`DELETE FROM users WHERE id = $1`, id)
	return err
}
