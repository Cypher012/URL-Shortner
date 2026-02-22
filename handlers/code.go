package handlers

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

type CodeParamReq struct {
	Code string `param:"code"`
}

func (h *Handler) CodeHandler(c *echo.Context) error {
	ctx := c.Request().Context()
	var req CodeParamReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request")
	}

	if req.Code == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Code is required")
	}

	link, err := h.queries.GetLinkByCode(ctx, req.Code)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Url link not found")
	}

	err = h.queries.IncrementClickCount(ctx, req.Code)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, "failed to increment click count")
	}

	return c.Redirect(http.StatusFound, link.LongUrl)
}

func (h *Handler) CodeStatHandler(c *echo.Context) error {
	ctx := c.Request().Context()
	var req CodeParamReq
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, "Invalid request")
	}

	if req.Code == "" {
		return echo.NewHTTPError(http.StatusBadRequest, "Code is required")
	}

	link, err := h.queries.GetLinkStats(ctx, req.Code)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, "Url link not found")
	}

	payload := CodeStatResponse{
		LongURL:    link.LongUrl,
		Code:       link.ShortCode,
		ClickCount: int(link.ClickCount),
		CreatedAt:  Timestamp(link.CreatedAt),
	}

	return c.JSON(http.StatusOK, payload)
}
