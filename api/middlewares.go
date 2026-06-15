package api

import (
	"net/http"
	"strings"
)

type Role string

func RequireRole(role Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			roles := r.Header.Get("X-User-Roles")
			if !strings.Contains(roles, string(role)) {
				http.Error(w, "forbidden", http.StatusForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

func RolesFromContext(r *http.Request) []string {
	roles := r.Header.Get("X-User-Roles")
	return strings.Split(roles, ",")
}
