package handler

import (
	"blog/internal/models"
	"net/http"
	"log"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (h *Handler) CreatePost(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	var req struct {
		Title  string        `json:"title"`
		BodyMD string        `json:"body_md"`
		Status string        `json:"status"`
		Tags   []models.Tag  `json:"tags"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	p := &models.Post{
		UserID: claims.UserID,
		Title:  req.Title,
		BodyMD: req.BodyMD,
		Status: req.Status,
		Tags:   req.Tags,
	}
	if err := h.posts.Create(p); err != nil {
		log.Printf("ERROR create post: %v", err)
		if ae, ok := err.(*models.AppError); ok {
			writeError(w, ae.Code, ae.Message)
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to create post")
		return
	}
	p.Username = claims.Username
	writeJSON(w, http.StatusCreated, p)
}

func (h *Handler) UpdatePost(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid post id")
		return
	}
	existing, err := h.posts.GetByID(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "post not found")
		return
	}
	if existing.UserID != claims.UserID {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
	var req struct {
		Title  string        `json:"title"`
		BodyMD string        `json:"body_md"`
		Status string        `json:"status"`
		Tags   []models.Tag  `json:"tags"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	existing.Title = req.Title
	existing.BodyMD = req.BodyMD
	existing.Status = req.Status
	existing.Tags = req.Tags
	if err := h.posts.Update(existing); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update post")
		return
	}
	writeJSON(w, http.StatusOK, existing)
}

func (h *Handler) DeletePost(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid post id")
		return
	}
	existing, err := h.posts.GetByID(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "post not found")
		return
	}
	if existing.UserID != claims.UserID {
		writeError(w, http.StatusForbidden, "forbidden")
		return
	}
	if err := h.posts.Delete(id); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to delete post")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetPost(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")
	slug := chi.URLParam(r, "slug")
	p, err := h.posts.GetBySlug(username, slug)
	if err != nil {
		writeError(w, http.StatusNotFound, "post not found")
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (h *Handler) ListPostsByUser(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")
	user, err := h.users.GetProfile(username)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	cursor := parseCursor(r)
	posts, err := h.posts.GetPostsByUser(user.ID, cursor)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get posts")
		return
	}
	writeJSON(w, http.StatusOK, buildPostsResponse(posts, cursor.Limit))
}

func (h *Handler) GetFeed(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	cursor := parseCursor(r)
	posts, err := h.posts.GetFeed(claims.UserID, cursor)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get feed")
		return
	}
	writeJSON(w, http.StatusOK, buildPostsResponse(posts, cursor.Limit))
}

func (h *Handler) FilterByTag(w http.ResponseWriter, r *http.Request) {
	tag := chi.URLParam(r, "tag")
	cursor := parseCursor(r)
	posts, err := h.posts.FilterByTag(tag, cursor)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to filter posts")
		return
	}
	writeJSON(w, http.StatusOK, buildPostsResponse(posts, cursor.Limit))
}

func (h *Handler) UploadImage(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "file too large")
		return
	}
	file, header, err := r.FormFile("image")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing image")
		return
	}
	defer file.Close()
	url, err := h.images.SaveImage(file, header)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": url})
}

func parseCursor(r *http.Request) models.Cursor {
	cursorStr := r.URL.Query().Get("cursor")
	limit := 10
	if cursorStr == "" {
		return models.Cursor{Limit: limit}
	}
	c, err := models.DecodeCursor(cursorStr)
	if err != nil {
		return models.Cursor{Limit: limit}
	}
	if c.Limit == 0 {
		c.Limit = limit
	}
	return c
}

func buildPostsResponse(posts []*models.Post, limit int) map[string]any {
	var nextCursor string
	if len(posts) == limit {
		last := posts[len(posts)-1]
		nextCursor = models.EncodeCursor(models.Cursor{
			CreatedAt: last.CreatedAt,
			ID:        last.ID,
			Limit:     limit,
		})
	}
	if posts == nil {
		posts = []*models.Post{}
	}
	return map[string]any{"posts": posts, "next_cursor": nextCursor}
}
