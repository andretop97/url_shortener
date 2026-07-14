package handler_test

import (
	"context"
	"time"

	"github.com/andretop97/url_shortener/internal/domain"
)

type mockLinkShortener struct {
	ShortenUrlFn func(ctx context.Context, url string, expiry time.Duration) (domain.Link, error)
}

func (m *mockLinkShortener) ShortenURL(ctx context.Context, url string, expiry time.Duration) (domain.Link, error) {
	return m.ShortenUrlFn(ctx, url, expiry)
}

type mockLinkResolver struct {
	GetUrlByShortCodeFn func(ctx context.Context, shortCode string) (*domain.Link, error)
}

func (m *mockLinkResolver) GetUrlByShortCode(ctx context.Context, shortCode string) (*domain.Link, error) {
	return m.GetUrlByShortCodeFn(ctx, shortCode)
}
