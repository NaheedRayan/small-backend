package httpapi

import (
	"context"
	"net/http"
	"strings"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/NaheedRayan/small-backend/internal/usecase"
	"github.com/google/uuid"
)

type userIDKey struct{}

// currentUser returns the logged-in user, or uuid.Nil for anonymous requests.
func currentUser(r *http.Request) uuid.UUID {
	id, _ := r.Context().Value(userIDKey{}).(uuid.UUID)
	return id
}

// Authenticate reads the bearer token. With required false, requests without
// one pass through as anonymous; a bad token is always rejected.
func Authenticate(auth *usecase.AuthUseCase, required bool) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")
			if header == "" && !required {
				next.ServeHTTP(w, r)
				return
			}
			token, ok := strings.CutPrefix(header, "Bearer ")
			if !ok {
				writeError(w, domain.ErrInvalidToken)
				return
			}
			id, err := auth.Authenticate(r.Context(), token)
			if err != nil {
				writeError(w, err)
				return
			}
			next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userIDKey{}, id)))
		})
	}
}
