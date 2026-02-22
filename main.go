package main

import (
	"fmt"
	"log"
	"net/http"

	db "github.com/Cypher012/url-shortner/db/sqlc"
	"github.com/Cypher012/url-shortner/handlers"
	"github.com/go-playground/validator/v10"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
	_ "modernc.org/sqlite"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal(".env not found")
	}

	// Open SQLite DB
	conn := InitConn()
	defer conn.Close()

	queries := db.New(conn)

	e := echo.New()
	e.Use(middleware.RequestLogger())

	e.Validator = &CustomValidator{validator: validator.New()}

	h := handlers.NewHandler(conn, queries, ToBase62, BuildUrl)

	fmt.Println(h)

	e.GET("/:code", h.CodeHandler)
	e.GET("/:code/stats", h.CodeStatHandler)

	e.GET("/", func(c *echo.Context) error {
		return c.String(http.StatusOK, "Hello, World!")
	})

	api := e.Group("/api")

	api.POST("/shorten", h.ShortenUrlHandler)

	if err := e.Start(":8080"); err != nil {
		e.Logger.Error("failed to start server", "error", err)
	}
}
