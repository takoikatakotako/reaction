package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/takoikatakotako/reaction/api/handler/response"
	"github.com/takoikatakotako/reaction/infrastructure"
)

// detailError は詳細 API のエラーを返す。
// ID が見つからないときは 404 で、ログは Info にする (存在しない ID を叩かれてもアラートを鳴らさない)。
// それ以外は 500 で、ログは Error のまま。
func detailError(c echo.Context, err error) error {
	if errors.Is(err, infrastructure.ErrNotFound) {
		slog.Info("detail not found", slog.String("uri", c.Request().RequestURI))
		return c.JSON(http.StatusNotFound, response.Message{Message: "Not Found"})
	}
	slog.Error(err.Error())
	return c.JSON(http.StatusInternalServerError, response.Message{Message: "Error!"})
}
