package httpapi

import (
	"context"
	"net/http"

	"github.com/NaheedRayan/small-backend/internal/usecase"
	"github.com/google/uuid"
)

type LikeHandler struct {
	likes *usecase.LikeUseCase
}

func NewLikeHandler(likes *usecase.LikeUseCase) *LikeHandler {
	return &LikeHandler{likes: likes}
}

func (h *LikeHandler) Like(w http.ResponseWriter, r *http.Request) {
	h.apply(w, r, h.likes.Like)
}

func (h *LikeHandler) Unlike(w http.ResponseWriter, r *http.Request) {
	h.apply(w, r, h.likes.Unlike)
}

func (h *LikeHandler) apply(w http.ResponseWriter, r *http.Request, action func(context.Context, uuid.UUID, uuid.UUID) error) {
	postID, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := action(r.Context(), postID, currentUser(r)); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
