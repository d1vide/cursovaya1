package repository

import (
	"blog/internal/models"

	"github.com/google/uuid"
)

type UserRepository interface {
	Create(u *models.User) error
	GetByID(id uuid.UUID) (*models.User, error)
	GetByUsername(username string) (*models.User, error)
	GetByEmail(email string) (*models.User, error)
	Update(u *models.User) error
	Search(query string) ([]*models.User, error)
}

type PostRepository interface {
	Create(p *models.Post) error
	GetByID(id uuid.UUID) (*models.Post, error)
	GetBySlug(username, slug string) (*models.Post, error)
	ListByUser(userID uuid.UUID, cursor models.Cursor) ([]*models.Post, error)
	ListFeed(userID uuid.UUID, cursor models.Cursor) ([]*models.Post, error)
	Update(p *models.Post) error
	Delete(id uuid.UUID) error
	FilterByTag(tag string, cursor models.Cursor) ([]*models.Post, error)
}

type SubscriptionRepository interface {
	Follow(followerID, followeeID uuid.UUID) error
	Unfollow(followerID, followeeID uuid.UUID) error
	GetFollowers(userID uuid.UUID) ([]*models.User, error)
	GetFollowing(userID uuid.UUID) ([]*models.User, error)
	IsFollowing(followerID, followeeID uuid.UUID) (bool, error)
}
