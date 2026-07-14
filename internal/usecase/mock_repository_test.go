package usecase_test

import (
	"context"

	"github.com/andretop97/url_shortener/internal/domain"
)

type mockLinkRepository struct {
	SaveFn            func(ctx context.Context, link domain.Link) error
	FindByShortCodeFn func(ctx context.Context, shortCode string) (domain.Link, error)
	IncrementClicksFn func(ctz context.Context, link domain.Link) error
}

func (m *mockLinkRepository) Save(ctx context.Context, link domain.Link) error {
	return m.SaveFn(ctx, link)
}

func (m *mockLinkRepository) FindByShortCode(ctx context.Context, shortCode string) (domain.Link, error) {
	return m.FindByShortCodeFn(ctx, shortCode)
}

func (m *mockLinkRepository) IncrementClicks(ctx context.Context, link domain.Link) error {
	return m.IncrementClicksFn(ctx, link)
}
