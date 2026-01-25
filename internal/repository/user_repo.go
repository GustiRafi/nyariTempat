package repository

import (
	"database/sql"
	"nyariTempat/internal/model"
	"time"
)

type UserRepository struct {
	DB *sql.DB
}

// Create inserts a new user into the database
func (r *UserRepository) Create(user *model.User) error {
	query := `
		INSERT INTO users (email, password, name, role, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id
	`
	now := time.Now()
	role := user.Role
	if role == "" {
		role = "admin"
	}

	return r.DB.QueryRow(query, user.Email, user.Password, user.Name, role, now, now).Scan(&user.ID)
}

// GetByEmail finds a user by email
func (r *UserRepository) GetByEmail(email string) (*model.User, error) {
	var user model.User
	query := `
		SELECT id, email, password, name, role, created_at, updated_at
		FROM users
		WHERE email = $1
	`
	err := r.DB.QueryRow(query, email).Scan(
		&user.ID, &user.Email, &user.Password, &user.Name, &user.Role,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetByID finds a user by ID
func (r *UserRepository) GetByID(id int64) (*model.User, error) {
	var user model.User
	query := `
		SELECT id, email, password, name, role, created_at, updated_at
		FROM users
		WHERE id = $1
	`
	err := r.DB.QueryRow(query, id).Scan(
		&user.ID, &user.Email, &user.Password, &user.Name, &user.Role,
		&user.CreatedAt, &user.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GetAll returns all users
func (r *UserRepository) GetAll() ([]model.User, error) {
	query := `
		SELECT id, email, name, role, created_at, updated_at
		FROM users
		ORDER BY id DESC
	`
	rows, err := r.DB.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var user model.User
		err := rows.Scan(&user.ID, &user.Email, &user.Name, &user.Role, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			continue
		}
		users = append(users, user)
	}

	return users, nil
}

// Update updates a user
func (r *UserRepository) Update(user *model.User) error {
	query := `
		UPDATE users
		SET email = $1, name = $2, role = $3, updated_at = $4
		WHERE id = $5
	`
	_, err := r.DB.Exec(query, user.Email, user.Name, user.Role, time.Now(), user.ID)
	return err
}

// UpdatePassword updates a user's password
func (r *UserRepository) UpdatePassword(id int64, hashedPassword string) error {
	query := `UPDATE users SET password = $1, updated_at = $2 WHERE id = $3`
	_, err := r.DB.Exec(query, hashedPassword, time.Now(), id)
	return err
}

// Delete removes a user by ID
func (r *UserRepository) Delete(id int64) error {
	query := `DELETE FROM users WHERE id = $1`
	_, err := r.DB.Exec(query, id)
	return err
}
