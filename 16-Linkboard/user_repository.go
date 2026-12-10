package main

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	RegisterUser(name, email, plainPassword string) error
	GetUserByEmail(email string) (*User, error)
	Authenticate(email, password string) (int, error)
}

type SQLUserRepository struct {
	db *sql.DB
}

var ErrInvalidCredential = errors.New("invalid credential")

func NewSQLUserRepository(db *sql.DB) UserRepository {
	return &SQLUserRepository{db}
}

func (repo *SQLUserRepository) RegisterUser(name, email, plainPassword string) error {
	ctx := context.Background()

	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	const insertUser = `INSERT INTO users(name, email, hashed_password) VALUES (?, ?, ?);`

	hp, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	result, err := tx.ExecContext(ctx, insertUser, name, email, string(hp))
	if err != nil {
		return err
	}

	userID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	const insertEvent = `INSERT INTO user_events(user_id, event_type, created_at) VALUES (?, ?, ?);`

	if _, err = tx.ExecContext(ctx, insertEvent, userID, "registered", time.Now()); err != nil {
		return err
	}

	return tx.Commit()
}

func (repo *SQLUserRepository) GetUserByEmail(email string) (*User, error) {
	// This is safer than SELECT * in case new columns are added.
	statement := `SELECT id, name, email, hashed_password, created_at FROM users WHERE email = ?;`

	row := repo.db.QueryRow(statement, email)
	var user User
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.HashedPassword, &user.CreatedAt)
	if err != nil {
		// sql.ErrNoRows - row not found error
		return nil, err
	}

	return &user, nil
}

// Authenticate better with UserService business layer
func (repo *SQLUserRepository) Authenticate(email, password string) (int, error) {
	user, err := repo.GetUserByEmail(email)
	if err != nil {
		return 0, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.HashedPassword), []byte(password))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return 0, ErrInvalidCredential
		}
		return 0, err
	}
	return user.ID, nil
}
