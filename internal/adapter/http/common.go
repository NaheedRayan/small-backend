package httpapi

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/NaheedRayan/small-backend/internal/usecase"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const maxBodyBytes = 1 << 20

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(dst); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return false
	}
	return true
}

func pathID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return uuid.Nil, false
	}
	return id, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}

// writeError maps known errors to a status and hides everything else.
func writeError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, domain.ErrNotFound):
		status = http.StatusNotFound
	case errors.Is(err, domain.ErrAlreadyExists), errors.Is(err, domain.ErrConflict), errors.Is(err, usecase.ErrPostNotPublished):
		status = http.StatusConflict
	case errors.Is(err, domain.ErrInvalidToken), errors.Is(err, usecase.ErrInvalidCredentials):
		status = http.StatusUnauthorized
	case errors.Is(err, usecase.ErrNotCommentOwner), errors.Is(err, usecase.ErrNotPostOwner), errors.Is(err, errNotSelf):
		status = http.StatusForbidden
	case errors.Is(err, usecase.ErrTitleRequired), errors.Is(err, usecase.ErrContentRequired),
		errors.Is(err, usecase.ErrPostAlreadyPublished), errors.Is(err, usecase.ErrCannotDeletePublished), errors.Is(err, usecase.ErrUsernameRequired),
		errors.Is(err, usecase.ErrInvalidEmail), errors.Is(err, usecase.ErrPasswordLength):
		status = http.StatusBadRequest
	}
	if status == http.StatusInternalServerError {
		log.Printf("internal error: %v", err)
		http.Error(w, "internal server error", status)
		return
	}
	http.Error(w, err.Error(), status)
}
