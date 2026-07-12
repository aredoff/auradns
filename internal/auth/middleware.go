package auth

import (
	"net/http"
	"strings"
)

func RequireSession(session *Session, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if isPublicPath(r) {
			next.ServeHTTP(w, r)
			return
		}
		if !session.Valid(r) {
			w.Header().Set("Content-Type", "application/json")
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func isPublicPath(r *http.Request) bool {
	if r.URL.Path == "/api/health" {
		return true
	}
	if r.URL.Path == "/api/login" && r.Method == http.MethodPost {
		return true
	}
	if !strings.HasPrefix(r.URL.Path, "/api") {
		return true
	}
	return false
}
