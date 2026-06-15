// Package api provide Openn API implementation
package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"

	"github.com/southclementide/web-webnoti/database"
)

type Server struct{ db *database.GormDatabase }

func NewServer(db *database.GormDatabase) Server {
	return Server{db: db}
}

func (s Server) ListUsers(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	roles := RolesFromContext(r)
	if !slices.Contains(roles, string(database.AdminUserRole)) {
		http.Error(w, http.StatusText(http.StatusForbidden), http.StatusForbidden)
		return
	}

	users, err := s.db.ListUsers(ctx)
	if err != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(users)
}

func (s Server) CreateUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Username == "" {
		http.Error(w, "username required", http.StatusBadRequest)
		return
	}

	available, err := s.db.IsUsernameAvailable(ctx, req.Username)
	if err != nil {
		slog.Error("checking username available", "username", req.Username, "err", err)
		http.Error(w, "failed checking user", http.StatusInternalServerError)
		return
	}
	if !available {
		slog.Info("username already taken", "username", req.Username)
		http.Error(w, "Username already taken", http.StatusConflict)
		return
	}

	user, err := s.db.CreateUser(r.Context(), req.Username, req.Password, database.UserRole(*req.Role))
	if err != nil {
		slog.Error("creating user", "err", err)
		http.Error(w, "failed creating user", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (s Server) DeleteUserByID(w http.ResponseWriter, r *http.Request, id string) {
	ctx := r.Context()

	_, err := s.db.DeleteUserByID(ctx, id)
	if err != nil {
		http.Error(w, "failed deleting user", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s Server) DeleteUserByName(w http.ResponseWriter, r *http.Request, username string) {
	ctx := r.Context()

	_, err := s.db.DeleteUserByUsername(ctx, username)
	if err != nil {
		http.Error(w, "failed deleting user", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
