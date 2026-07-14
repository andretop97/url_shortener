package usecase

import "context"

type URLChecker interface {
	IsURLValid(ctx context.Context, url string) bool
}
