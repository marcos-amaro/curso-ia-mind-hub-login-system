package main

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

var db *sql.DB

// initDB inicializa la conexión a la base de datos
func initDB() error {
	var err error

	// Crear la base de datos si no existe
	db, err = sql.Open("sqlite", "./users.db")
	if err != nil {
		return err
	}

	// Crear la tabla de usuarios
	createTableSQL := `
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		username TEXT UNIQUE NOT NULL,
		email TEXT UNIQUE NOT NULL,
		password TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err = db.Exec(createTableSQL)
	if err != nil {
		return err
	}

	log.Println("Base de datos inicializada correctamente")
	return nil
}

// closeDB cierra la conexión a la base de datos
func closeDB() {
	if db != nil {
		db.Close()
	}
}

// getUserByUsername busca un usuario por nombre de usuario
func getUserByUsername(username string) (*User, error) {
	var user User
	query := "SELECT id, username, email, password, created_at FROM users WHERE username = ?"

	err := db.QueryRow(query, username).Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// getUserByEmail busca un usuario por email
func getUserByEmail(email string) (*User, error) {
	var user User
	query := "SELECT id, username, email, password, created_at FROM users WHERE email = ?"

	err := db.QueryRow(query, email).Scan(&user.ID, &user.Username, &user.Email, &user.Password, &user.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &user, nil
}

// createUser crea un nuevo usuario en la base de datos
func createUser(username, email, hashedPassword string) error {
	query := "INSERT INTO users (username, email, password) VALUES (?, ?, ?)"
	_, err := db.Exec(query, username, email, hashedPassword)
	return err
}
