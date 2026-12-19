package handler

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/takoikatakotako/reaction/infrastructure"
)

func TestDetailError(t *testing.T) {
	cases := []struct {
		name  string
		err   error
		code  int
		level string
	}{
		{"見つからなければ 404 で Info", infrastructure.ErrNotFound, http.StatusNotFound, "INFO"},
		{"包まれていても 404 で Info", fmt.Errorf("get: %w", infrastructure.ErrNotFound), http.StatusNotFound, "INFO"},
		{"ほかのエラーは 500 で Error", errors.New("dynamodb: timeout"), http.StatusInternalServerError, "ERROR"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// ログのレベルも見る (404 のままログだけ ERROR に戻ると、Slack への誤通知が再発する)
			var logs bytes.Buffer
			previous := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
			defer slog.SetDefault(previous)

			req := httptest.NewRequest(http.MethodGet, "/api/reaction/detail/$%7Bid%7D", nil)
			rec := httptest.NewRecorder()
			if assert.NoError(t, detailError(echo.New().NewContext(req, rec), tc.err)) {
				assert.Equal(t, tc.code, rec.Code)
			}
			var entry struct {
				Level string `json:"level"`
			}
			if assert.NoError(t, json.Unmarshal(logs.Bytes(), &entry), "ログが 1 行出ていること") {
				assert.Equal(t, tc.level, entry.Level)
			}
		})
	}
}
