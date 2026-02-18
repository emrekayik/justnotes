package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

var db *sql.DB

func InitDB() {
	var err error
	// ensure the data directory exists
	err = os.MkdirAll("./data", 0750)
	if err != nil && !os.IsExist(err) {
		log.Fatal(err)
	}


	db, err = sql.Open("sqlite3", "./data/notes.db")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Database opened successfully")

	createTables()
}

func createTables() {
	createNotebooksTable := `
	CREATE TABLE IF NOT EXISTS notebooks (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		title TEXT NOT NULL,
		color TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`

	_, err := db.Exec(createNotebooksTable)
	if err != nil {
		log.Fatal(err)
	}

	createNotesTable := `
	CREATE TABLE IF NOT EXISTS notes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		notebook_id INTEGER,
		title TEXT,
		content TEXT,
		category TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (notebook_id) REFERENCES notebooks (id) ON DELETE CASCADE
	);`

	_, err = db.Exec(createNotesTable)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("Tables created successfully")
}
