package service

import (
	"blog/internal/models"
	"blog/internal/repository"

	"github.com/google/uuid"
)

type UserService struct {
	userRepo  repository.UserRepository
	subRepo   repository.SubscriptionRepository
	imageService *ImageService
}

func NewUserService(userRepo repository.UserRepository, subRepo repository.SubscriptionRepository, imageService *ImageService) *UserService {
	return &UserService{userRepo: userRepo, subRepo: subRepo, imageService: imageService}
}

func (s *UserService) GetProfile(username string) (*models.User, error) {
	return s.userRepo.GetByUsername(username)
}

func (s *UserService) GetByID(id uuid.UUID) (*models.User, error) {
	return s.userRepo.GetByID(id)
}

func (s *UserService) UpdateProfile(u *models.User) error {
	return s.userRepo.Update(u)
}

func (s *UserService) Search(query string) ([]*models.User, error) {
	return s.userRepo.Search(query)
}

func (s *UserService) Follow(followerID, followeeID uuid.UUID) error {
	if followerID == followeeID {
		return models.ErrValidation("cannot follow yourself")
	}
	return s.subRepo.Follow(followerID, followeeID)
}

func (s *UserService) Unfollow(followerID, followeeID uuid.UUID) error {
	return s.subRepo.Unfollow(followerID, followeeID)
}

func (s *UserService) GetFollowers(userID uuid.UUID) ([]*models.User, error) {
	return s.subRepo.GetFollowers(userID)
}

func (s *UserService) GetFollowing(userID uuid.UUID) ([]*models.User, error) {
	return s.subRepo.GetFollowing(userID)
}

func (s *UserService) IsFollowing(followerID, followeeID uuid.UUID) (bool, error) {
	return s.subRepo.IsFollowing(followerID, followeeID)
}
