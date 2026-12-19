package handler

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/takoikatakotako/reaction/infrastructure"
)

func TestDetailError(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code int
	}{
		{"見つからなければ 404", infrastructure.ErrNotFound, http.StatusNotFound},
		{"包まれていても 404", fmt.Errorf("get: %w", infrastructure.ErrNotFound), http.StatusNotFound},
		{"ほかのエラーは 500", errors.New("dynamodb: timeout"), http.StatusInternalServerError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/reaction/detail/$%7Bid%7D", nil)
			rec := httptest.NewRecorder()
			if assert.NoError(t, detailError(echo.New().NewContext(req, rec), tc.err)) {
				assert.Equal(t, tc.code, rec.Code)
			}
		})
	}
}
