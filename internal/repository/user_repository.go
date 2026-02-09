package repository

import (
	"database/sql"
	"fmt"

	"github.com/username/eventhub/internal/domain"
)

type UserRepository struct {
	DB *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{DB: db}
}

func (r *UserRepository) CreateUser(u domain.User) (int64, error) {
	query := `
		INSERT INTO users (email, password_hash, role, created_at) 
		VALUES ($1, $2, $3, $4)
		RETURNING id`

	var id int64
	err := r.DB.QueryRow(query, u.Email, u.Password, u.Role, u.CreatedAt).Scan(&id)

	if err != nil {
		return 0, fmt.Errorf("error creating user: %w", err)
	}
	return id, nil
}

func (r *UserRepository) GetUserByEmail(email string) (*domain.User, error) {
	query := `
		SELECT id, email, password_hash, role, created_at 
		FROM users 
		WHERE email = $1`

	var u domain.User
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
	rows, err := r.DB.Query("SELECT id, email, role FROM users ORDER BY id ASC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []domain.User{}

	for rows.Next() {
		var u domain.User
		if err := rows.Scan(&u.ID, &u.Email, &u.Role); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (r *UserRepository) DeleteUser(id int64) error {
	tx, err := r.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec("DELETE FROM reviews WHERE user_id = $1", id); err != nil {
		return err
	}

	if _, err := tx.Exec("DELETE FROM bookings WHERE user_id = $1", id); err != nil {
		return err
	}

	if _, err := tx.Exec("DELETE FROM reviews WHERE event_id IN (SELECT id FROM events WHERE organizer_id = $1)", id); err != nil {
		return err
	}

	if _, err := tx.Exec("DELETE FROM bookings WHERE event_id IN (SELECT id FROM events WHERE organizer_id = $1)", id); err != nil {
		return err
	}

	if _, err := tx.Exec("DELETE FROM ticket_types WHERE event_id IN (SELECT id FROM events WHERE organizer_id = $1)", id); err != nil {
		return err
	}

	if _, err := tx.Exec("DELETE FROM events WHERE organizer_id = $1", id); err != nil {
		return err
	}

	if _, err := tx.Exec("DELETE FROM users WHERE id = $1", id); err != nil {
		return err
	}

	return tx.Commit()
}
