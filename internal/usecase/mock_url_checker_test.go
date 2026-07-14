package usecase_test

import (
	"context"
)

type mockURLChecker struct {
	IsURLValidFn func(ctx context.Context, url string) bool
}

func (m *mockURLChecker) IsURLValid(ctx context.Context, url string) bool {
	return m.IsURLValidFn(ctx, url)
}
