package httpapi

import (
	"net/http"
	"time"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/NaheedRayan/small-backend/internal/usecase"
)

type CommentHandler struct {
	comments *usecase.CommentUseCase
}

func NewCommentHandler(comments *usecase.CommentUseCase) *CommentHandler {
	return &CommentHandler{comments: comments}
}

type commentRequest struct {
	Content string `json:"content"`
}

type commentResponse struct {
	ID        string `json:"id"`
	PostID    string `json:"post_id"`
	UserID    string `json:"user_id"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

func toCommentResponse(c *domain.Comment) commentResponse {
	return commentResponse{ID: c.ID.String(), PostID: c.PostID.String(), UserID: c.UserID.String(), Content: c.Content, CreatedAt: c.CreatedAt.Format(time.RFC3339)}
}

func (h *CommentHandler) Add(w http.ResponseWriter, r *http.Request) {
	postID, ok := pathID(w, r)
	var req commentRequest
	if !ok || !decodeJSON(w, r, &req) {
		return
	}
	comment, err := h.comments.Add(r.Context(), postID, currentUser(r), req.Content)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toCommentResponse(comment))
}

func (h *CommentHandler) List(w http.ResponseWriter, r *http.Request) {
	postID, ok := pathID(w, r)
	if !ok {
		return
	}
	comments, err := h.comments.List(r.Context(), postID)
	if err != nil {
		writeError(w, err)
		return
	}
	out := make([]commentResponse, len(comments))
	for i, c := range comments {
		out[i] = toCommentResponse(c)
	}
	writeJSON(w, http.StatusOK, out)
}

func (h *CommentHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.comments.Delete(r.Context(), id, currentUser(r)); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
