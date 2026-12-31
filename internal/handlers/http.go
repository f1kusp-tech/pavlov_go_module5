package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/mail"
	"net/url"

	"go-pet-shop/internal/storage"

	"github.com/go-chi/chi"
	"github.com/go-chi/render"
)

func Decode(w http.ResponseWriter, r *http.Request, dst any) bool {
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if decoder.Decode(dst) != nil || decoder.Decode(new(any)) != io.EOF {
		BadRequest(w, r, "Invalid JSON payload")
		return false
	}
	return true
}

func BadRequest(w http.ResponseWriter, r *http.Request, message string) {
	render.Status(r, http.StatusBadRequest)
	render.JSON(w, r, map[string]string{"error": "Bad request", "message": message})
}

func StorageError(w http.ResponseWriter, r *http.Request, log *slog.Logger, err error) {
	switch {
	case errors.Is(err, storage.ErrInsufficientStock), errors.Is(err, storage.ErrOrderPaid):
		render.Status(r, http.StatusConflict)
		message := "Insufficient stock"
		if errors.Is(err, storage.ErrOrderPaid) {
			message = "Order already paid"
		}
		render.JSON(w, r, map[string]string{"error": message})
	case errors.Is(err, storage.ErrProductInUse):
		render.Status(r, http.StatusConflict)
		render.JSON(w, r, map[string]string{"error": "Product is referenced by an order"})
	case errors.Is(err, storage.ErrNotFound):
		render.Status(r, http.StatusNotFound)
		render.JSON(w, r, map[string]string{"error": "Not found"})
	case errors.Is(err, storage.ErrEmailTaken):
		BadRequest(w, r, "Email already registered")
	case errors.Is(err, storage.ErrInvalidInput):
		BadRequest(w, r, "Invalid input")
	default:
		log.Error("storage operation failed", "error", err)
		render.Status(r, http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{"error": "Internal server error"})
	}
}

func ValidEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email && len(email) <= 254
}

func EmailFromPath(w http.ResponseWriter, r *http.Request) (string, bool) {
	email := chi.URLParam(r, "email")
	// Chi использует RawPath для адресов с экранированными символами.
	if r.URL.RawPath != "" {
		decoded, err := url.PathUnescape(email)
		if err != nil {
			BadRequest(w, r, "Invalid email encoding")
			return "", false
		}
		email = decoded
	}
	if r.URL.RawQuery != "" || !ValidEmail(email) {
		BadRequest(w, r, "Valid email path parameter required")
		return "", false
	}
	return email, true
}
