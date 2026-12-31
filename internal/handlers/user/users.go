package user

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"go-pet-shop/internal/handlers"
	"go-pet-shop/internal/models"

	"github.com/go-chi/chi"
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

func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Post("/users", h.CreateUser)
	r.Get("/users", h.GetAllUsers)
	r.Get("/users/{email}", h.GetUserByEmail)
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var u models.User
	if !handlers.Decode(w, r, &u) {
		return
	}
	u.Name = strings.TrimSpace(u.Name)
	u.Email = strings.TrimSpace(u.Email)
	if u.Name == "" || strings.ContainsRune(u.Name, 0) || !handlers.ValidEmail(u.Email) {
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
	if r.URL.RawQuery != "" {
		handlers.BadRequest(w, r, "No query parameters expected")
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
	email, ok := handlers.EmailFromPath(w, r)
	if !ok {
		return
	}
	u, err := h.storage.GetUserByEmail(r.Context(), email)
	if err != nil {
		handlers.StorageError(w, r, h.log, err)
		return
	}
	render.JSON(w, r, u)
}
