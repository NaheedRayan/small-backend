package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/NaheedRayan/small-backend/internal/domain"
	"github.com/NaheedRayan/small-backend/internal/usecase"
	"github.com/google/uuid"
)

type PostHandler struct {
	postUsecase *usecase.PostUseCase
}

func NewPostHandler(u *usecase.PostUseCase) *PostHandler {
	return &PostHandler{postUsecase: u}
}

type createPostRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

type postResponse struct {
	ID          string  `json:"id"`
	Title       string  `json:"title"`
	Content     string  `json:"content"`
	AuthorID    string  `json:"author_id"`
	Status      string  `json:"status"`
	PublishedAt *string `json:"published_at,omitempty"`
	Likes       int     `json:"likes"`
	Comments    int     `json:"comments"`
	Version     int     `json:"version"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

type updatePostRequest struct {
	Title   string `json:"title"`
	Content string `json:"content"`
	Version *int   `json:"version"` // optional
}

func toPostResponse(p *domain.Post) postResponse {
	resp := postResponse{
		ID:        p.ID.String(),
		Title:     p.Title,
		Content:   p.Content,
		AuthorID:  p.AuthorId.String(),
		Status:    string(p.Status),
		Likes:     p.Likes,
		Comments:  p.Comments,
		Version:   p.Version,
		CreatedAt: p.CreatedAt.Format(time.RFC3339),
		UpdatedAt: p.UpdatedAt.Format(time.RFC3339),
	}
	if p.PublishedAt != nil {
		publishedAt := p.PublishedAt.Format(time.RFC3339)
		resp.PublishedAt = &publishedAt
	}
	return resp
}

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) {
	var req createPostRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	post := &domain.Post{
		Title:    req.Title,
		Content:  req.Content,
		AuthorId: currentUser(r),
		Status:   domain.PostStatusDraft,
	}
	if err := h.postUsecase.CreatePost(r.Context(), post); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toPostResponse(post))
}

func (h *PostHandler) GetPostByID(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	post, err := h.postUsecase.GetPostByID(r.Context(), currentUser(r), id)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toPostResponse(post))
}

// GetAllPosts lists published posts. Page with ?limit=N&after=<last post ID>.
func (h *PostHandler) GetAllPosts(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	var limit int
	var after uuid.UUID
	var err error
	if v := query.Get("limit"); v != "" {
		if limit, err = strconv.Atoi(v); err != nil || limit < 1 {
			http.Error(w, "invalid limit", http.StatusBadRequest)
			return
		}
	}
	if v := query.Get("after"); v != "" {
		if after, err = uuid.Parse(v); err != nil {
			http.Error(w, "invalid after", http.StatusBadRequest)
			return
		}
	}
	posts, err := h.postUsecase.ListPublished(r.Context(), after, limit)
	if err != nil {
		writeError(w, err)
		return
	}
	responses := make([]postResponse, len(posts))
	for i, p := range posts {
		responses[i] = toPostResponse(p)
	}
	writeJSON(w, http.StatusOK, responses)
}

func (h *PostHandler) UpdatePost(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	var req updatePostRequest
	if !ok || !decodeJSON(w, r, &req) {
		return
	}
	post, err := h.postUsecase.UpdatePost(r.Context(), currentUser(r), id, req.Title, req.Content, req.Version)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toPostResponse(post))
}

func (h *PostHandler) DeletePost(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.postUsecase.DeletePost(r.Context(), currentUser(r), id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *PostHandler) PublishPost(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.postUsecase.PublishPost(r.Context(), currentUser(r), id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
