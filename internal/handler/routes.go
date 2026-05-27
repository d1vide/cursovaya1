package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(h.RateLimitMiddleware)

	r.Post("/api/auth/register", h.Register)
	r.Post("/api/auth/login", h.Login)

	r.Group(func(r chi.Router) {
		r.Use(h.OptionalAuthMiddleware)
		r.Get("/api/users/{username}", h.GetProfile)
		r.Get("/api/users/{username}/posts", h.ListPostsByUser)
		r.Get("/api/users/{username}/followers", h.GetFollowers)
		r.Get("/api/users/{username}/following", h.GetFollowing)
		r.Get("/api/posts/{username}/{slug}", h.GetPost)
		r.Get("/api/posts/tag/{tag}", h.FilterByTag)
		r.Get("/api/users", h.SearchUsers)
	})

	r.Group(func(r chi.Router) {
		r.Use(h.AuthMiddleware)
		r.Put("/api/profile", h.UpdateProfile)
		r.Post("/api/profile/avatar", h.UploadAvatar)
		r.Post("/api/posts", h.CreatePost)
		r.Put("/api/posts/{id}", h.UpdatePost)
		r.Delete("/api/posts/{id}", h.DeletePost)
		r.Post("/api/posts/upload-image", h.UploadImage)
		r.Get("/api/feed", h.GetFeed)
		r.Post("/api/users/{id}/follow", h.Follow)
		r.Delete("/api/users/{id}/follow", h.Unfollow)
	})

	return r
}
