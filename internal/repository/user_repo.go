package repository

import (
	"blog/internal/models"
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresUserRepo struct {
	db *pgxpool.Pool
}

func NewPostgresUserRepo(db *pgxpool.Pool) *PostgresUserRepo {
	return &PostgresUserRepo{db: db}
}

func (r *PostgresUserRepo) Create(u *models.User) error {
	u.ID = uuid.New()
	_, err := r.db.Exec(context.Background(),
		`INSERT INTO users (id, username, email, password_hash, bio, avatar_path, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, NOW())`,
		u.ID, u.Username, u.Email, u.PasswordHash, u.Bio, u.AvatarPath)
	return err
}

func (r *PostgresUserRepo) GetByID(id uuid.UUID) (*models.User, error) {
	u := &models.User{}
	err := r.db.QueryRow(context.Background(),
		`SELECT id, username, email, password_hash, bio, avatar_path, created_at FROM users WHERE id = $1`, id).
		Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Bio, &u.AvatarPath, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrNotFound("user not found")
	}
	return u, err
}

func (r *PostgresUserRepo) GetByUsername(username string) (*models.User, error) {
	u := &models.User{}
	err := r.db.QueryRow(context.Background(),
		`SELECT id, username, email, password_hash, bio, avatar_path, created_at FROM users WHERE username = $1`, username).
		Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Bio, &u.AvatarPath, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrNotFound("user not found")
	}
	return u, err
}

func (r *PostgresUserRepo) GetByEmail(email string) (*models.User, error) {
	u := &models.User{}
	err := r.db.QueryRow(context.Background(),
		`SELECT id, username, email, password_hash, bio, avatar_path, created_at FROM users WHERE email = $1`, email).
		Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Bio, &u.AvatarPath, &u.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrNotFound("user not found")
	}
	return u, err
}

func (r *PostgresUserRepo) Update(u *models.User) error {
	_, err := r.db.Exec(context.Background(),
		`UPDATE users SET bio = $1, avatar_path = $2 WHERE id = $3`,
		u.Bio, u.AvatarPath, u.ID)
	return err
}

func (r *PostgresUserRepo) Search(query string) ([]*models.User, error) {
	rows, err := r.db.Query(context.Background(),
		`SELECT id, username, email, bio, avatar_path, created_at FROM users
		 WHERE username ILIKE '%' || $1 || '%' LIMIT 20`, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []*models.User
	for rows.Next() {
		u := &models.User{}
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Bio, &u.AvatarPath, &u.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}
