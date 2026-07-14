package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andretop97/url_shortener/internal/domain"
)

type LinkRepository struct {
	pool *pgxpool.Pool
}

func NewLinkRepository(pool *pgxpool.Pool) *LinkRepository {
	return &LinkRepository{
		pool: pool,
	}
}

func (r *LinkRepository) Save(ctx context.Context, link domain.Link) error {
	_, err := r.pool.Exec(ctx, "INSERT INTO link (id, original_url, short_code, clicks, created_at, expired_at) VALUES ($1, $2, $3, $4, $5, $6)",
		link.Id, link.URL, link.ShortCode, link.Clicks, link.CreatedAt, link.ExpiredAt)
	return err
}

func (r *LinkRepository) FindByShortCode(ctx context.Context, shortCode string) (domain.Link, error) {
	result := r.pool.QueryRow(ctx, "SELECT id, original_url, short_code, clicks, created_at, expired_at FROM link WHERE short_code = $1", shortCode)

	var link domain.Link
	err := result.Scan(&link.Id, &link.URL, &link.ShortCode, &link.Clicks, &link.CreatedAt, &link.ExpiredAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Link{}, domain.ErrLinkNotFound
		}
		return domain.Link{}, err
	}
	return link, nil
}

func (r *LinkRepository) IncrementClicks(ctx context.Context, link domain.Link) error {
	_, err := r.pool.Exec(ctx, "UPDATE link SET clicks = clicks + 1 WHERE id = $1", link.Id)
	return err
}
