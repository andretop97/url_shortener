package infra

import (
	"context"
	"net/http"
)

type URLChecker struct {
}

func NewURLChecker() *URLChecker {
	return &URLChecker{}
}

func (u *URLChecker) IsURLValid(ctx context.Context, url string) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)

	if err != nil {
		return false
	}

	result, err := http.DefaultClient.Do(req)
	if err != nil {
		return false
	}

	if result.StatusCode >= 500 {
		return false
	}

	if result.StatusCode >= 400 && result.StatusCode < 500 {
		return false
	}

	return true
}
