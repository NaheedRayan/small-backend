package httpapi

import (
	"errors"
	"net/http"
	"time"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/NaheedRayan/small-backend/internal/usecase"
	"github.com/google/uuid"
)

type UserHandler struct {
	users *usecase.UserUseCase
	auth  *usecase.AuthUseCase
}

func NewUserHandler(users *usecase.UserUseCase, auth *usecase.AuthUseCase) *UserHandler {
	return &UserHandler{users: users, auth: auth}
}

var errNotSelf = errors.New("you can only change your own account")

// ownID returns the path ID only if it is the logged-in user's.
func ownID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, ok := pathID(w, r)
	if ok && id != currentUser(r) {
		writeError(w, errNotSelf)
		return id, false
	}
	return id, ok
}

type userRequest struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

// userResponse deliberately has no password field.
type userResponse struct {
	ID        string `json:"id"`
	Username  string `json:"username"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
}

func toUserResponse(u *domain.User) userResponse {
	return userResponse{ID: u.ID.String(), Username: u.Username, Email: u.Email, CreatedAt: u.CreatedAt.Format(time.RFC3339)}
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req userRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	user, err := h.users.Register(r.Context(), req.Username, req.Email, req.Password)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toUserResponse(user))
}

func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	user, err := h.users.Get(r.Context(), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserResponse(user))
}

func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := ownID(w, r)
	var req userRequest
	if !ok || !decodeJSON(w, r, &req) {
		return
	}
	user, err := h.users.Update(r.Context(), id, req.Username, req.Email)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toUserResponse(user))
}

func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := ownID(w, r)
	if !ok {
		return
	}
	if err := h.auth.RevokeUser(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}
	if err := h.users.Delete(r.Context(), id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
