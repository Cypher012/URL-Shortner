package handlers

import (
	"database/sql"
	"net/http"
	"time"

	db "github.com/Cypher012/url-shortner/db/sqlc"
	"github.com/labstack/echo/v5"
)

type LongURlReq struct {
	URL string `json:"url" validator:"required,url"`
}

func (h *Handler) ShortenUrlHandler(c *echo.Context) error {
	var longUrl LongURlReq
	ctx := c.Request().Context()

	if err := c.Bind(&longUrl); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request body")
	}

	if err := c.Validate(longUrl); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid URL format")
	}

	// Check if URL already exists in DB
	dbLink, err := h.queries.GetLinkByLongURL(ctx, longUrl.URL)
	if err == nil {
		url := h.buildUrl(dbLink.ShortCode)
		payload := LinkResponse{
			ShortUrl:  url,
			ShortCode: dbLink.ShortCode,
			Message:   "link already existed",
		}
		return c.JSON(http.StatusOK, payload)
	}

	// 1. Begin Transaction
	tx, err := h.db.BeginTx(ctx, nil)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to start transaction")
	}
	defer tx.Rollback()

	// 2. Use the transaction with SQLC
	qtx := h.queries.WithTx(tx)

	// 3. Insert without short_code
	ExpiresAt := sql.NullInt64{
		Int64: time.Now().Add(7 * 24 * time.Hour).Unix(),
		Valid: true,
	}

	newLink, err := qtx.CreateLink(ctx, db.CreateLinkParams{
		LongUrl:   longUrl.URL,
		ExpiresAt: ExpiresAt,
	})

	// .Encode ID to toBase62
	shortCode := h.toBase62(newLink.ID)

	// 5. Update with short_code
	err = qtx.UpdateShortCode(ctx, db.UpdateShortCodeParams{
		ShortCode: shortCode,
		ID:        newLink.ID,
	})
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to update short code")
	}

	// 6. Commit only if everything succeeded
	if err := tx.Commit(); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "Failed to commit transaction")
	}

	return c.JSON(http.StatusCreated, LinkResponse{
		ShortUrl:  h.buildUrl(shortCode),
		ShortCode: shortCode,
		Message:   "short url created successfully",
	})
}
