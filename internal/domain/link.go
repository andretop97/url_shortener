package domain

import (
	"context"
	"errors"
	"time"
)

type Link struct {
	Id        string
	URL       string
	ShortCode string
	Clicks    int
	CreatedAt time.Time
	ExpiredAt time.Time
}

var (
	ErrLinkNotFound = errors.New("link not found")
	ErrLinkExpired  = errors.New("link expired")
	ErrLinkInvalid  = errors.New("link invalid")
)

func (l *Link) IsExpired() bool {
	if l.ExpiredAt.IsZero() {
		return false
	}
	return time.Now().After(l.ExpiredAt)
}

type LinkRepository interface {
	Save(ctx context.Context, link Link) error
	FindByShortCode(ctx context.Context, shortCode string) (Link, error)
	IncrementClicks(ctx context.Context, link Link) error
}
