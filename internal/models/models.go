package models

import (
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID           uuid.UUID `json:"id"`
	Username     string    `json:"username"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Bio          string    `json:"bio"`
	AvatarPath   string    `json:"avatar_path"`
	CreatedAt    time.Time `json:"created_at"`
}

func (u *User) Validate() error {
	if u.Username == "" || u.Email == "" {
		return ErrValidation("username and email are required")
	}
	return nil
}

func (u *User) HashPassword(pwd string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(pwd), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hash)
	return nil
}

func (u *User) CheckPassword(pwd string) bool {
	return bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(pwd)) == nil
}

type Post struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Username  string    `json:"username"`
	Title     string    `json:"title"`
	Slug      string    `json:"slug"`
	BodyMD    string    `json:"body_md"`
	BodyHTML  string    `json:"body_html"`
	Status    string    `json:"status"`
	Tags      []Tag     `json:"tags"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (p *Post) Validate() error {
	if p.Title == "" {
		return ErrValidation("title is required")
	}
	return nil
}

type Tag struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func (t *Tag) Validate() error {
	if t.Name == "" {
		return ErrValidation("tag name is required")
	}
	return nil
}

type Subscription struct {
	FollowerID uuid.UUID `json:"follower_id"`
	FolloweeID uuid.UUID `json:"followee_id"`
	CreatedAt  time.Time `json:"created_at"`
}

type AppError struct {
	Message string
	Code    int
}

func (e *AppError) Error() string { return e.Message }

func ErrValidation(msg string) *AppError {
	return &AppError{Message: msg, Code: 400}
}

func ErrNotFound(msg string) *AppError {
	return &AppError{Message: msg, Code: 404}
}

func ErrUnauthorized(msg string) *AppError {
	return &AppError{Message: msg, Code: 401}
}
