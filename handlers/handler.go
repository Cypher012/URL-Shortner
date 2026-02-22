package handlers

import (
	"database/sql"

	db "github.com/Cypher012/url-shortner/db/sqlc"
)

type Handler struct {
	queries  *db.Queries
	db       *sql.DB
	toBase62 func(int64) string
	buildUrl func(string) string
}

func NewHandler(db *sql.DB, queries *db.Queries, toBase62 func(int64) string, buildUrl func(string) string) *Handler {
	return &Handler{db: db, queries: queries, toBase62: toBase62, buildUrl: buildUrl}
}
