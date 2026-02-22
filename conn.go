package main

import (
	"database/sql"
	"log"

	"github.com/pressly/goose/v3"
)

func InitConn() *sql.DB {
	// Open SQLite DB
	conn, err := sql.Open("sqlite", "./shortener.db")
	if err != nil {
		log.Fatal("failed to open db:", err)
	}

	// Replace the os.ReadFile block with this
	if err := goose.SetDialect("sqlite3"); err != nil {
		log.Fatal(err)
	}
	if err := goose.Up(conn, "db/migrations"); err != nil {
		log.Fatal("migration failed:", err)
	}

	return conn
}
