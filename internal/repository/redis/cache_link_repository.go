package redis

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/andretop97/url_shortener/internal/domain"
	rdb "github.com/redis/go-redis/v9"
)

type CacheLinkRepository struct {
	linkRepository domain.LinkRepository
	redisClient    *rdb.Client
}

func NewCacheLinkRepository(linkRepository domain.LinkRepository, redisClient *rdb.Client) *CacheLinkRepository {
	return &CacheLinkRepository{
		linkRepository: linkRepository,
		redisClient:    redisClient,
	}
}

func (r *CacheLinkRepository) Save(ctx context.Context, link domain.Link) error {
	err := r.linkRepository.Save(ctx, link)
	if err != nil {
		return err
	}
	linkJSON, err := json.Marshal(link)
	if err != nil {
		return err
	}
	var expiration time.Duration
	if !link.ExpiredAt.IsZero() {
		expiration = time.Until(link.ExpiredAt)
	}
	_, err = r.redisClient.Set(ctx, link.ShortCode, linkJSON, expiration).Result()
	if err != nil {
		slog.Error("Erro ao salvar o cache ", "err", err.Error())
	}
	return nil
}

func (r *CacheLinkRepository) FindByShortCode(ctx context.Context, shortCode string) (domain.Link, error) {
	link, err := r.redisClient.Get(ctx, shortCode).Result()
	if err == nil {
		linkDomain := domain.Link{}
		err = json.Unmarshal([]byte(link), &linkDomain)
		if err != nil {
			return domain.Link{}, err
		}
		return linkDomain, nil
	}

	result, err := r.linkRepository.FindByShortCode(ctx, shortCode)
	if err != nil {
		return domain.Link{}, err
	}
	return result, nil
}

func (r *CacheLinkRepository) IncrementClicks(ctx context.Context, link domain.Link) error {
	err := r.linkRepository.IncrementClicks(ctx, link)
	if err != nil {
		return err
	}

	result := r.redisClient.Del(ctx, link.ShortCode)

	if result.Err() != nil {
		return result.Err()
	}
	return nil
}
