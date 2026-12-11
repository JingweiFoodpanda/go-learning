package main

import (
	"database/sql"
	"fmt"
	"io"
	"log"
	"os"
	"testing"
	"time"

	"github.com/golangcollege/sessions"
)

var testDB *sql.DB
var testApp *application

func TestMain(m *testing.M) {
	fmt.Println("Starting tests...")
	var err error
	testDB, err = sql.Open("sqlite", ":memory:")
	if err != nil {
		panic(err)
	}
	if err = testDB.Ping(); err != nil {
		panic(err)
	}
	testApp = setupApp(testDB)
	if err = setupTestSchema(testDB); err != nil {
		panic(err)
	}
	code := m.Run()
	testDB.Close()
	fmt.Println("Finished tests...")
	os.Exit(code)
}

func setupTestSchema(db *sql.DB) error {
	schema := `
CREATE TABLE IF NOT EXISTS users (
     id INTEGER PRIMARY KEY AUTOINCREMENT,
     name TEXT NOT NULL,
     email TEXT NOT NULL UNIQUE,
     hashed_password TEXT NOT NULL,
     created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS user_events (
   id INTEGER PRIMARY KEY AUTOINCREMENT,
   user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
   event_type TEXT NOT NULL,
   created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS posts (
     id INTEGER PRIMARY KEY AUTOINCREMENT,
     url TEXT NOT NULL,
     title TEXT NOT NULL,
     user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
     created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS comments (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    body TEXT NOT NULL,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    post_id INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS votes (
     user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
     post_id INTEGER NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
     created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
     PRIMARY KEY (user_id, post_id)
);
`
	_, err := db.Exec(schema)
	return err
}

func cleanupTestSchema(t *testing.T) {
	queries := []string{
		"DELETE FROM votes",
		"DELETE FROM comments",
		"DELETE FROM posts",
		"DELETE FROM user_events",
		"DELETE FROM users",
	}

	for _, q := range queries {
		if _, err := testDB.Exec(q); err != nil {
			t.Fatalf("failed to clean test data (%s): %v", q, err)
		}
	}
}

func setupApp(db *sql.DB) *application {
	session := sessions.New([]byte("session-key-created-for-testing"))
	session.Lifetime = 24 * time.Hour

	app := &application{
		errorLog:    log.New(io.Discard, "", 0),
		infoLog:     log.New(io.Discard, "", 0),
		userRepo:    NewSQLUserRepository(db),
		postRepo:    NewSQLPostRepository(db),
		templateDir: "./templates",
		session:     session,
	}

	return app
}
