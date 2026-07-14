package usecase

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"time"

	"github.com/andretop97/url_shortener/internal/domain"
	"github.com/google/uuid"
)

type Shorten struct {
	repository domain.LinkRepository
	urlChecker URLChecker
}

func NewShorten(repository domain.LinkRepository, urlChecker URLChecker) *Shorten {
	return &Shorten{
		repository: repository,
		urlChecker: urlChecker,
	}
}

func (s *Shorten) ShortenURL(ctx context.Context, url string, expiry time.Duration) (domain.Link, error) {
	if !s.urlChecker.IsURLValid(ctx, url) {
		return domain.Link{}, domain.ErrLinkInvalid
	}

	shortCode, err := generateShortCode()
	if err != nil {
		return domain.Link{}, err
	}

	expiredAt := time.Time{}
	if expiry != 0 {
		expiredAt = time.Now().Add(expiry)
	}

	link := domain.Link{
		URL:       url,
		Id:        uuid.NewString(),
		ShortCode: shortCode,
		Clicks:    0,
		CreatedAt: time.Now(),
		ExpiredAt: expiredAt,
	}

	err = s.repository.Save(ctx, link)
	if err != nil {
		return domain.Link{}, err
	}
	return link, err
}

func generateShortCode() (string, error) {
	b := make([]byte, 8)

	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	return base64.URLEncoding.EncodeToString(b)[:8], nil
}
