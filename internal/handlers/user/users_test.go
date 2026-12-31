package user

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"

	"github.com/stretchr/testify/require"
)

type fakeUsers struct {
	created models.User
	email   string
	listed  bool
	err     error
}

func (s *fakeUsers) CreateUser(_ context.Context, u models.User) error { s.created = u; return s.err }
func (s *fakeUsers) GetUserByEmail(_ context.Context, email string) (models.User, error) {
	s.email = email
	return models.User{ID: 1, Name: "Ann", Email: email}, s.err
}
func (s *fakeUsers) GetAllUsers(context.Context) ([]models.User, error) {
	s.listed = true
	return []models.User{}, s.err
}

func TestUsers(t *testing.T) {
	const body = `{"name":" Ann ","email":"ann@example.com"}`
	dbErr := errors.New("database failed")
	for _, tc := range []struct {
		method, path, body string
		err                error
		status             int
	}{
		{"POST", "/users", body, nil, 201},
		{"POST", "/users", body, storage.ErrEmailTaken, 400},
		{"POST", "/users", body, dbErr, 500},
		{"POST", "/users", "{", nil, 400},
		{"POST", "/users", `{"name":" ","email":"a@example.com"}`, nil, 400},
		{"POST", "/users", `{"name":"Ann","email":"invalid"}`, nil, 400},
		{"GET", "/users", "", nil, 200},
		{"GET", "/users", "", dbErr, 500},
		{"GET", "/users?email=ann@example.com", "", nil, 200},
		{"GET", "/users?email=ann@example.com", "", storage.ErrNotFound, 404},
		{"GET", "/users?email=ann@example.com", "", dbErr, 500},
		{"GET", "/users?email=", "", nil, 400},
		{"GET", "/users?email=invalid", "", nil, 400},
		{"GET", "/users?email=%XX", "", nil, 400},
		{"GET", "/users?email=a@b.com&email=c@d.com", "", nil, 400},
		{"GET", "/users?name=Ann", "", nil, 400},
	} {
		t.Run(tc.method+" "+tc.path+" "+http.StatusText(tc.status), func(t *testing.T) {
			store := &fakeUsers{err: tc.err}
			h := New(slog.Default(), store)
			w := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
			if tc.method == "GET" {
				h.GetAllUsers(w, req)
			} else {
				h.CreateUser(w, req)
			}
			require.Equal(t, tc.status, w.Code)
			require.NotContains(t, w.Body.String(), dbErr.Error())
			if tc.status < 300 {
				switch {
				case tc.method == "POST":
					require.JSONEq(t, `{"status":"User created successfully"}`, w.Body.String())
				case tc.path == "/users":
					require.JSONEq(t, `[]`, w.Body.String())
				default:
					require.JSONEq(t, `{"ID":1,"Name":"Ann","Email":"ann@example.com"}`, w.Body.String())
				}
			}
			switch {
			case tc.status == 400 && tc.err == nil:
				require.Equal(t, &fakeUsers{}, store)
			case tc.method == "POST":
				require.Equal(t, models.User{Name: "Ann", Email: "ann@example.com"}, store.created)
			case tc.path == "/users":
				require.True(t, store.listed)
			default:
				require.Equal(t, "ann@example.com", store.email)
			}
		})
	}
}
