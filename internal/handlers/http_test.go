package handlers

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-pet-shop/internal/storage"

	"github.com/stretchr/testify/require"
)

func TestHealth(t *testing.T) {
	w := httptest.NewRecorder()
	StatusHandler(w, httptest.NewRequest(http.MethodGet, "/health", nil))
	require.Equal(t, http.StatusOK, w.Code)
	require.JSONEq(t, `{"status":"OK"}`, w.Body.String())
}

func TestWrappedStorageErrors(t *testing.T) {
	for _, tc := range []struct {
		err    error
		status int
		body   string
	}{
		{storage.ErrInvalidInput, 400, `{"error":"Bad request","message":"Invalid input"}`},
		{storage.ErrNotFound, 404, `{"error":"Not found"}`},
		{storage.ErrEmailTaken, 400, `{"error":"Bad request","message":"Email already registered"}`},
	} {
		t.Run(tc.err.Error(), func(t *testing.T) {
			w := httptest.NewRecorder()
			StorageError(w, httptest.NewRequest(http.MethodGet, "/", nil), slog.Default(), fmt.Errorf("query: %w", tc.err))
			require.Equal(t, tc.status, w.Code)
			require.JSONEq(t, tc.body, w.Body.String())
		})
	}
}
