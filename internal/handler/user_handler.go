package handler

import (
	"blog/internal/models"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

func (h *Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")
	user, err := h.users.GetProfile(username)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	claims := getClaims(r)
	resp := map[string]any{
		"user":        user,
		"is_following": false,
	}
	if claims != nil && claims.UserID != user.ID {
		isFollowing, _ := h.users.IsFollowing(claims.UserID, user.ID)
		resp["is_following"] = isFollowing
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	var req struct {
		Bio string `json:"bio"`
	}
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request")
		return
	}
	user, err := h.users.GetByID(claims.UserID)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	user.Bio = req.Bio
	if err := h.users.UpdateProfile(user); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update profile")
		return
	}
	writeJSON(w, http.StatusOK, user)
}

func (h *Handler) UploadAvatar(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		writeError(w, http.StatusBadRequest, "file too large")
		return
	}
	file, header, err := r.FormFile("avatar")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing avatar")
		return
	}
	defer file.Close()
	path, err := h.images.SaveAvatar(claims.UserID, file, header)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	user, _ := h.users.GetByID(claims.UserID)
	user.AvatarPath = path
	h.users.UpdateProfile(user)
	writeJSON(w, http.StatusOK, map[string]string{"avatar_path": path})
}

func (h *Handler) SearchUsers(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	users, err := h.users.Search(q)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "search failed")
		return
	}
	if users == nil {
		writeJSON(w, http.StatusOK, []*models.User{})
		return
	}
	writeJSON(w, http.StatusOK, users)
}

func (h *Handler) Follow(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	followeeID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	if err := h.users.Follow(claims.UserID, followeeID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) Unfollow(w http.ResponseWriter, r *http.Request) {
	claims := getClaims(r)
	followeeID, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}
	if err := h.users.Unfollow(claims.UserID, followeeID); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to unfollow")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetFollowers(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")
	user, err := h.users.GetProfile(username)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	followers, err := h.users.GetFollowers(user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get followers")
		return
	}
	if followers == nil {
		writeJSON(w, http.StatusOK, []*models.User{})
		return
	}
	writeJSON(w, http.StatusOK, followers)
}

func (h *Handler) GetFollowing(w http.ResponseWriter, r *http.Request) {
	username := chi.URLParam(r, "username")
	user, err := h.users.GetProfile(username)
	if err != nil {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	following, err := h.users.GetFollowing(user.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get following")
		return
	}
	if following == nil {
		writeJSON(w, http.StatusOK, []*models.User{})
		return
	}
	writeJSON(w, http.StatusOK, following)
}
