package repository

import (
	"blog/internal/models"
	"context"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresPostRepo struct {
	db *pgxpool.Pool
}

func NewPostgresPostRepo(db *pgxpool.Pool) *PostgresPostRepo {
	return &PostgresPostRepo{db: db}
}

func (r *PostgresPostRepo) Create(p *models.Post) error {
	p.ID = uuid.New()
	tx, err := r.db.Begin(context.Background())
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())

	err = tx.QueryRow(context.Background(),
		`INSERT INTO posts (id, user_id, title, slug, body_md, body_html, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW(), NOW())
		RETURNING created_at, updated_at`,
		p.ID, p.UserID, p.Title, p.Slug, p.BodyMD, p.BodyHTML, p.Status).
		Scan(&p.CreatedAt, &p.UpdatedAt)
	if err != nil {
		return err
	}

	for _, tag := range p.Tags {
		var tagID int
		err = tx.QueryRow(context.Background(),
			`INSERT INTO tags (name) VALUES ($1) ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name RETURNING id`,
			tag.Name).Scan(&tagID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(context.Background(),
			`INSERT INTO post_tags (post_id, tag_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, p.ID, tagID)
		if err != nil {
			return err
		}
	}
	return tx.Commit(context.Background())
}

func (r *PostgresPostRepo) GetByID(id uuid.UUID) (*models.Post, error) {
	p := &models.Post{}
	err := r.db.QueryRow(context.Background(),
		`SELECT p.id, p.user_id, u.username, p.title, p.slug, p.body_md, p.body_html, p.status, p.created_at, p.updated_at
		 FROM posts p JOIN users u ON p.user_id = u.id WHERE p.id = $1`, id).
		Scan(&p.ID, &p.UserID, &p.Username, &p.Title, &p.Slug, &p.BodyMD, &p.BodyHTML, &p.Status, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrNotFound("post not found")
	}
	if err != nil {
		return nil, err
	}
	p.Tags, err = r.getTags(p.ID)
	return p, err
}

func (r *PostgresPostRepo) GetBySlug(username, slug string) (*models.Post, error) {
	p := &models.Post{}
	err := r.db.QueryRow(context.Background(),
		`SELECT p.id, p.user_id, u.username, p.title, p.slug, p.body_md, p.body_html, p.status, p.created_at, p.updated_at
		 FROM posts p JOIN users u ON p.user_id = u.id WHERE u.username = $1 AND p.slug = $2`, username, slug).
		Scan(&p.ID, &p.UserID, &p.Username, &p.Title, &p.Slug, &p.BodyMD, &p.BodyHTML, &p.Status, &p.CreatedAt, &p.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrNotFound("post not found")
	}
	if err != nil {
		return nil, err
	}
	p.Tags, err = r.getTags(p.ID)
	return p, err
}

func (r *PostgresPostRepo) ListByUser(userID uuid.UUID, cursor models.Cursor) ([]*models.Post, error) {
	limit := cursor.Limit
	if limit == 0 {
		limit = 10
	}
	var rows pgx.Rows
	var err error
	if cursor.ID == uuid.Nil {
		rows, err = r.db.Query(context.Background(),
			`SELECT p.id, p.user_id, u.username, p.title, p.slug, p.body_md, p.body_html, p.status, p.created_at, p.updated_at
			 FROM posts p JOIN users u ON p.user_id = u.id WHERE p.user_id = $1
			 ORDER BY p.created_at DESC, p.id DESC LIMIT $2`, userID, limit)
	} else {
		rows, err = r.db.Query(context.Background(),
			`SELECT p.id, p.user_id, u.username, p.title, p.slug, p.body_md, p.body_html, p.status, p.created_at, p.updated_at
			 FROM posts p JOIN users u ON p.user_id = u.id
			 WHERE p.user_id = $1 AND (p.created_at, p.id) < ($2, $3)
			 ORDER BY p.created_at DESC, p.id DESC LIMIT $4`, userID, cursor.CreatedAt, cursor.ID, limit)
	}
	if err != nil {
		return nil, err
	}
	return r.scanPosts(rows)
}

func (r *PostgresPostRepo) ListFeed(userID uuid.UUID, cursor models.Cursor) ([]*models.Post, error) {
	limit := cursor.Limit
	if limit == 0 {
		limit = 10
	}
	var rows pgx.Rows
	var err error
	if cursor.ID == uuid.Nil {
		rows, err = r.db.Query(context.Background(),
			`SELECT p.id, p.user_id, u.username, p.title, p.slug, p.body_md, p.body_html, p.status, p.created_at, p.updated_at
			 FROM posts p JOIN users u ON p.user_id = u.id
			 JOIN subscriptions s ON s.followee_id = p.user_id
			 WHERE s.follower_id = $1 AND p.status = 'published'
			 ORDER BY p.created_at DESC, p.id DESC LIMIT $2`, userID, limit)
	} else {
		rows, err = r.db.Query(context.Background(),
			`SELECT p.id, p.user_id, u.username, p.title, p.slug, p.body_md, p.body_html, p.status, p.created_at, p.updated_at
			 FROM posts p JOIN users u ON p.user_id = u.id
			 JOIN subscriptions s ON s.followee_id = p.user_id
			 WHERE s.follower_id = $1 AND p.status = 'published' AND (p.created_at, p.id) < ($2, $3)
			 ORDER BY p.created_at DESC, p.id DESC LIMIT $4`, userID, cursor.CreatedAt, cursor.ID, limit)
	}
	if err != nil {
		return nil, err
	}
	return r.scanPosts(rows)
}

func (r *PostgresPostRepo) Update(p *models.Post) error {
	tx, err := r.db.Begin(context.Background())
	if err != nil {
		return err
	}
	defer tx.Rollback(context.Background())

	_, err = tx.Exec(context.Background(),
		`UPDATE posts SET title = $1, body_md = $2, body_html = $3, status = $4, updated_at = NOW() WHERE id = $5`,
		p.Title, p.BodyMD, p.BodyHTML, p.Status, p.ID)
	if err != nil {
		return err
	}

	_, err = tx.Exec(context.Background(), `DELETE FROM post_tags WHERE post_id = $1`, p.ID)
	if err != nil {
		return err
	}

	for _, tag := range p.Tags {
		var tagID int
		err = tx.QueryRow(context.Background(),
			`INSERT INTO tags (name) VALUES ($1) ON CONFLICT (name) DO UPDATE SET name = EXCLUDED.name RETURNING id`,
			tag.Name).Scan(&tagID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(context.Background(),
			`INSERT INTO post_tags (post_id, tag_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, p.ID, tagID)
		if err != nil {
			return err
		}
	}
	return tx.Commit(context.Background())
}

func (r *PostgresPostRepo) Delete(id uuid.UUID) error {
	_, err := r.db.Exec(context.Background(), `DELETE FROM posts WHERE id = $1`, id)
	return err
}

func (r *PostgresPostRepo) FilterByTag(tag string, cursor models.Cursor) ([]*models.Post, error) {
	limit := cursor.Limit
	if limit == 0 {
		limit = 10
	}
	var rows pgx.Rows
	var err error
	if cursor.ID == uuid.Nil {
		rows, err = r.db.Query(context.Background(),
			`SELECT p.id, p.user_id, u.username, p.title, p.slug, p.body_md, p.body_html, p.status, p.created_at, p.updated_at
			 FROM posts p JOIN users u ON p.user_id = u.id
			 JOIN post_tags pt ON pt.post_id = p.id JOIN tags t ON t.id = pt.tag_id
			 WHERE t.name = $1 AND p.status = 'published'
			 ORDER BY p.created_at DESC, p.id DESC LIMIT $2`, tag, limit)
	} else {
		rows, err = r.db.Query(context.Background(),
			`SELECT p.id, p.user_id, u.username, p.title, p.slug, p.body_md, p.body_html, p.status, p.created_at, p.updated_at
			 FROM posts p JOIN users u ON p.user_id = u.id
			 JOIN post_tags pt ON pt.post_id = p.id JOIN tags t ON t.id = pt.tag_id
			 WHERE t.name = $1 AND p.status = 'published' AND (p.created_at, p.id) < ($2, $3)
			 ORDER BY p.created_at DESC, p.id DESC LIMIT $4`, tag, cursor.CreatedAt, cursor.ID, limit)
	}
	if err != nil {
		return nil, err
	}
	return r.scanPosts(rows)
}

func (r *PostgresPostRepo) scanPosts(rows pgx.Rows) ([]*models.Post, error) {
	defer rows.Close()
	var posts []*models.Post
	for rows.Next() {
		p := &models.Post{}
		if err := rows.Scan(&p.ID, &p.UserID, &p.Username, &p.Title, &p.Slug, &p.BodyMD, &p.BodyHTML, &p.Status, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		tags, _ := r.getTags(p.ID)
		p.Tags = tags
		posts = append(posts, p)
	}
	return posts, nil
}

func (r *PostgresPostRepo) getTags(postID uuid.UUID) ([]models.Tag, error) {
	rows, err := r.db.Query(context.Background(),
		`SELECT t.id, t.name FROM tags t JOIN post_tags pt ON t.id = pt.tag_id WHERE pt.post_id = $1`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tags []models.Tag
	for rows.Next() {
		var t models.Tag
		if err := rows.Scan(&t.ID, &t.Name); err != nil {
			return nil, err
		}
		tags = append(tags, t)
	}
	if tags == nil {
		tags = []models.Tag{}
	}
	return tags, nil
}


