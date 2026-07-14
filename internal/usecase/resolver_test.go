package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/andretop97/url_shortener/internal/domain"
	"github.com/andretop97/url_shortener/internal/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolver(t *testing.T) {

	cases := []struct {
		name          string
		shortCode     string
		wantExpired   bool
		wantErr       bool
		expectedError error
	}{
		{"Retorna link válido", "Valid", false, false, nil},
		{"Retorna link valido e expirado", "Expired", true, true, domain.ErrLinkExpired},
		{"Retorna link não encontrado", "notFound", false, true, domain.ErrLinkNotFound},
		{"Falha ao incrementar click", "Increment", false, true, nil},
	}

	for _, tc := range cases {
		mockLinkRepository := &mockLinkRepository{
			FindByShortCodeFn: func(ctx context.Context, shortCode string) (domain.Link, error) {
				if shortCode == "Valid" {
					return domain.Link{
						ShortCode: "Valid",
						URL:       "http://valid.com",
						ExpiredAt: time.Now().Add(1 * time.Hour),
					}, nil
				}

				if shortCode == "Expired" {
					return domain.Link{
						ShortCode: "Expired",
						URL:       "http://expired.com",
						ExpiredAt: time.Now().Add(-1 * time.Hour),
					}, nil
				}

				if shortCode == "Increment" {
					return domain.Link{
						ShortCode: "Increment",
						URL:       "http://increment.com",
						ExpiredAt: time.Now().Add(1 * time.Hour),
					}, nil
				}
				return domain.Link{}, domain.ErrLinkNotFound
			},
			IncrementClicksFn: func(ctx context.Context, link domain.Link) error {
				if link.ExpiredAt.Before(time.Now()) {
					return domain.ErrLinkExpired
				}
				if link.ShortCode == "Increment" {
					return errors.New("Generic error db")
				}
				return nil
			},
		}

		t.Run(tc.name, func(t *testing.T) {
			resolver := usecase.NewResolver(mockLinkRepository)

			link, err := resolver.GetUrlByShortCode(context.Background(), tc.shortCode)

			if tc.wantErr {
				require.Error(t, err)
				if tc.expectedError != nil {
					assert.Equal(t, tc.expectedError, err)
				}
				return
			}

			require.NoError(t, err)
			require.NotNil(t, link)

			assert.Equal(t, tc.shortCode, link.ShortCode)
			assert.Equal(t, tc.wantExpired, link.IsExpired())
		})
	}
}
