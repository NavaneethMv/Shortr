package utils

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func InitializeDataBase() {
	log.Println("Initializing database...")
	db, err := sql.Open("sqlite3", "./urls.db")
	if err != nil {
		log.Println("DB could not be loaded")
	}
	defer db.Close()
	sqlQueryDefault := `
		CREATE TABLE IF NOT EXISTS urls (
			id INTEGER NOT NULL PRIMARY KEY,
			original_url TEXT,
			shortened_url TEXT,
			time DATETIME NOT NULL
		)
	`
	_, err = db.Exec(sqlQueryDefault)
	if err != nil {
		fmt.Println("DB could not be initialized")
	}
	fmt.Println("Database initialized successfully")
}

func SaveEntry(original_url string, shortened_url string) {
	db, err := sql.Open("sqlite3", "./urls.db")
	if err != nil {
		log.Println("DB could not be loaded")
		return
	}
	defer db.Close()

	sqlQueryInsert := `
		INSERT INTO urls (original_url, shortened_url, time)
		VALUES (?, ?, datetime('now'))
	`
	_, err = db.Exec(sqlQueryInsert, original_url, shortened_url)
	if err != nil {
		log.Println("Error saving entry to database:", err)
	} else {
		log.Println("Entry saved successfully")
	}
}

func GetEntry(code string) (string, error) {
	db, err := sql.Open("sqlite3", "./urls.db")
	if err != nil {
		log.Println("DB could not be loaded")
	}
	defer db.Close()

	sqlQuery := `SELECT original_url FROM urls WHERE shortened_url=?`
	row := db.QueryRow(sqlQuery, code)

	var original_url string
	err = row.Scan(&original_url)
	if err != nil {
		log.Println("Error retrieving entry from database:", err)
		return "", err
	}
	return original_url, nil
}
