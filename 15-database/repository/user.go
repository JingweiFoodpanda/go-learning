package repository

import (
	"context"
	"database/sql"
	"go-learning/15-database/models"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	RegisterUser(name, email, hashedPassword string) error
	GetUserByEmail(email string) (*models.User, error)
}

type SQLUserRepository struct {
	db *sql.DB
}

func NewSQLUserRepository(db *sql.DB) UserRepository {
	return &SQLUserRepository{db}
}

func (repo *SQLUserRepository) RegisterUser(name, email, hashedPassword string) error {
	ctx := context.Background()

	tx, err := repo.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	const insertUser = `INSERT INTO users(name, email, hashed_password) VALUES (?, ?, ?);`

	hp, err := bcrypt.GenerateFromPassword([]byte(hashedPassword), bcrypt.DefaultCost)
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

func (repo *SQLUserRepository) GetUserByEmail(email string) (*models.User, error) {
	// This is safer than SELECT * in case new columns are added.
	statement := `SELECT id, name, email, hashed_password, created_at FROM users WHERE email = ?;`

	row := repo.db.QueryRow(statement, email)
	var user models.User
	err := row.Scan(&user.ID, &user.Name, &user.Email, &user.HashedPassword, &user.CreatedAt)
	if err != nil {
		// sql.ErrNoRows - row not found error
		return nil, err
	}

	return &user, nil
}
