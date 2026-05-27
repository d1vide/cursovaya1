package service

import (
	"blog/internal/models"
	"blog/internal/repository"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

type JWTClaims struct {
	UserID   uuid.UUID `json:"user_id"`
	Username string    `json:"username"`
	jwt.RegisteredClaims
}

func (c *JWTClaims) Valid() error {
	if time.Now().After(c.ExpiresAt.Time) {
		return models.ErrUnauthorized("token expired")
	}
	return nil
}

type AuthService struct {
	userRepo  repository.UserRepository
	jwtSecret string
	tokenTTL  time.Duration
}

func NewAuthService(userRepo repository.UserRepository, jwtSecret string) *AuthService {
	return &AuthService{userRepo: userRepo, jwtSecret: jwtSecret, tokenTTL: 72 * time.Hour}
}

func (s *AuthService) Register(u *models.User, password string) error {
	if err := u.Validate(); err != nil {
		return err
	}
	if err := u.HashPassword(password); err != nil {
		return err
	}
	return s.userRepo.Create(u)
}

func (s *AuthService) Login(email, pwd string) (string, error) {
	u, err := s.userRepo.GetByEmail(email)
	if err != nil {
		return "", models.ErrUnauthorized("invalid credentials")
	}
	if !u.CheckPassword(pwd) {
		return "", models.ErrUnauthorized("invalid credentials")
	}
	claims := &JWTClaims{
		UserID:   u.ID,
		Username: u.Username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(s.tokenTTL)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

func (s *AuthService) ParseToken(tokenStr string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenStr, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, models.ErrUnauthorized("invalid signing method")
		}
		return []byte(s.jwtSecret), nil
	})
	if err != nil || !token.Valid {
		return nil, models.ErrUnauthorized("invalid token")
	}
	claims, ok := token.Claims.(*JWTClaims)
	if !ok {
		return nil, models.ErrUnauthorized("invalid token claims")
	}
	return claims, nil
}
