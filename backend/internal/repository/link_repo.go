package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"shortify/backend/internal/models"
)

type LinkRepository struct {
	db *pgxpool.Pool
}

func NewLinkRepository(db *pgxpool.Pool) *LinkRepository {
	return &LinkRepository{db: db}
}

func (r *LinkRepository) Create(ctx context.Context, code, originalURL string, expiresAt *time.Time) (*models.Link, error) {
	l := &models.Link{}
	err := r.db.QueryRow(ctx, `
		INSERT INTO links (code, original_url, expires_at)
		VALUES ($1, $2, $3)
		RETURNING id, code, original_url, click_count, expires_at, created_at`,
		code, originalURL, expiresAt,
	).Scan(&l.ID, &l.Code, &l.OriginalURL, &l.ClickCount, &l.ExpiresAt, &l.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrCodeTaken
		}
		return nil, err
	}
	return l, nil
}

func (r *LinkRepository) GetByCode(ctx context.Context, code string) (*models.Link, error) {
	l := &models.Link{}
	err := r.db.QueryRow(ctx, `
		SELECT id, code, original_url, click_count, expires_at, created_at
		FROM links WHERE code = $1`, code,
	).Scan(&l.ID, &l.Code, &l.OriginalURL, &l.ClickCount, &l.ExpiresAt, &l.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return l, nil
}
