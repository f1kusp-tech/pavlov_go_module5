package user

import (
	"context"
	"log/slog"
	"net/http"
	"net/mail"
	"net/url"
	"strings"

	"go-pet-shop/internal/handlers"
	"go-pet-shop/internal/models"

	"github.com/go-chi/render"
)

type Users interface {
	CreateUser(context.Context, models.User) error
	GetUserByEmail(context.Context, string) (models.User, error)
	GetAllUsers(context.Context) ([]models.User, error)
}

type Handler struct {
	log     *slog.Logger
	storage Users
}

func New(log *slog.Logger, storage Users) *Handler { return &Handler{log: log, storage: storage} }

func validEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	return err == nil && addr.Address == email && len(email) <= 254
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var u models.User
	if !handlers.Decode(w, r, &u) {
		return
	}
	u.Name = strings.TrimSpace(u.Name)
	u.Email = strings.TrimSpace(u.Email)
	if u.Name == "" || strings.ContainsRune(u.Name, 0) || !validEmail(u.Email) {
		handlers.BadRequest(w, r, "Name and valid email required")
		return
	}
	u.ID = 0
	if err := h.storage.CreateUser(r.Context(), u); err != nil {
		handlers.StorageError(w, r, h.log, err)
		return
	}
	render.Status(r, http.StatusCreated)
	render.JSON(w, r, map[string]string{"status": "User created successfully"})
}

func (h *Handler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	query, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || len(query) > 1 || (len(query) == 1 && !query.Has("email")) {
		handlers.BadRequest(w, r, "Invalid email query")
		return
	}
	if query.Has("email") {
		h.GetUserByEmail(w, r)
		return
	}
	users, err := h.storage.GetAllUsers(r.Context())
	if err != nil {
		handlers.StorageError(w, r, h.log, err)
		return
	}
	render.JSON(w, r, users)
}

func (h *Handler) GetUserByEmail(w http.ResponseWriter, r *http.Request) {
	emails := r.URL.Query()["email"]
	if len(emails) != 1 || !validEmail(emails[0]) {
		handlers.BadRequest(w, r, "Valid email required")
		return
	}
	u, err := h.storage.GetUserByEmail(r.Context(), emails[0])
	if err != nil {
		handlers.StorageError(w, r, h.log, err)
		return
	}
	render.JSON(w, r, u)
}
