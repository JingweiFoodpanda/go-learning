package main

import (
	"database/sql"
	"fmt"
	"go-learning/15-database/repository"
	"log"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

var schema = `
CREATE TABLE IF NOT EXISTS users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    email TEXT NOT NULL,
    hashed_password BLOB NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`

var eventSchema = `
CREATE TABLE IF NOT EXISTS user_events (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	user_id INTEGER NOT NULL,
	event_type TEXT NOT NULL,
	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);
`

func main() {
	dbName := "users_database.db"

	db, err := connectToDatabase(dbName)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := repository.NewSQLUserRepository(db)

	//createUserTable(db)
	//createEventTable(db)

	//lastID, err := createUser(db, "Jane", "jane@doe.com", "password")
	//if err != nil {
	//	log.Fatal(err)
	//}
	//
	//lastID, err = createUser(db, "John", "john@doe.com", "asdf")
	//if err != nil {
	//	log.Fatal(err)
	//}
	//
	//lastID, err = createUser(db, "Mark", "mark@doe.com", "2345")
	//if err != nil {
	//	log.Fatal(err)
	//}
	//
	//lastID, err = createUser(db, "Lucas", "lucas@doe.com", "qwer")
	//if err != nil {
	//	log.Fatal(err)
	//}
	//
	//lastID, err = createUser(db, "Jack", "jack@doe.com", "zxcv")
	//if err != nil {
	//	log.Fatal(err)
	//}
	//fmt.Println("Created last ID:", lastID)

	jane, err := repo.GetUserByEmail("jane@doe.com")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(jane)

	//if err := RegisterUser(db, "Leah", "leah@123.com", "asdffff"); err != nil {
	//	log.Fatal(err)
	//}
}

func createUserTable(db *sql.DB) {
	_, err := db.Exec(schema)
	if err != nil {
		log.Fatal(err)
	}
}

func createEventTable(db *sql.DB) error {
	_, err := db.Exec(eventSchema)
	return err
}

func createUser(db *sql.DB, name, email, hashedPassword string) (int64, error) {
	statement := `INSERT INTO users(name, email, hashed_password) VALUES (?, ?, ?);`

	hp, err := bcrypt.GenerateFromPassword([]byte(hashedPassword), bcrypt.DefaultCost)
	if err != nil {
		return 0, err
	}
	result, err := db.Exec(statement, name, email, string(hp))
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func connectToDatabase(name string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", name)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		return nil, err
	}

	fmt.Println("Connected to database")
	return db, nil
}
