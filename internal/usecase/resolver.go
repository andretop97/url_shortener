package usecase

import (
	"context"

	"github.com/andretop97/url_shortener/internal/domain"
)

type Resolver struct {
	repository domain.LinkRepository
}

func NewResolver(repository domain.LinkRepository) *Resolver {
	return &Resolver{
		repository: repository,
	}
}

func (r *Resolver) GetUrlByShortCode(ctx context.Context, shortCode string) (*domain.Link, error) {

	link, err := r.repository.FindByShortCode(ctx, shortCode)
	if err != nil {
		return nil, err
	}

	if link.IsExpired() {
		return nil, domain.ErrLinkExpired
	}

	err = r.repository.IncrementClicks(ctx, link)
	if err != nil {
		return nil, err
	}

	return &link, nil
}
