package repository

import (
	"blog/internal/models"
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresSubscriptionRepo struct {
	db *pgxpool.Pool
}

func NewPostgresSubscriptionRepo(db *pgxpool.Pool) *PostgresSubscriptionRepo {
	return &PostgresSubscriptionRepo{db: db}
}

func (r *PostgresSubscriptionRepo) Follow(followerID, followeeID uuid.UUID) error {
	_, err := r.db.Exec(context.Background(),
		`INSERT INTO subscriptions (follower_id, followee_id, created_at) VALUES ($1, $2, NOW()) ON CONFLICT DO NOTHING`,
		followerID, followeeID)
	return err
}

func (r *PostgresSubscriptionRepo) Unfollow(followerID, followeeID uuid.UUID) error {
	_, err := r.db.Exec(context.Background(),
		`DELETE FROM subscriptions WHERE follower_id = $1 AND followee_id = $2`,
		followerID, followeeID)
	return err
}

func (r *PostgresSubscriptionRepo) GetFollowers(userID uuid.UUID) ([]*models.User, error) {
	rows, err := r.db.Query(context.Background(),
		`SELECT u.id, u.username, u.email, u.bio, u.avatar_path, u.created_at
		 FROM users u JOIN subscriptions s ON s.follower_id = u.id WHERE s.followee_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	return scanUserRows(rows)
}

func (r *PostgresSubscriptionRepo) GetFollowing(userID uuid.UUID) ([]*models.User, error) {
	rows, err := r.db.Query(context.Background(),
		`SELECT u.id, u.username, u.email, u.bio, u.avatar_path, u.created_at
		 FROM users u JOIN subscriptions s ON s.followee_id = u.id WHERE s.follower_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	return scanUserRows(rows)
}

func (r *PostgresSubscriptionRepo) IsFollowing(followerID, followeeID uuid.UUID) (bool, error) {
	var exists bool
	err := r.db.QueryRow(context.Background(),
		`SELECT EXISTS(SELECT 1 FROM subscriptions WHERE follower_id = $1 AND followee_id = $2)`,
		followerID, followeeID).Scan(&exists)
	return exists, err
}

func scanUserRows(rows pgx.Rows) ([]*models.User, error) {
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
