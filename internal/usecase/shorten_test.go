package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/andretop97/url_shortener/internal/domain"
	"github.com/andretop97/url_shortener/internal/usecase"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestShorten(t *testing.T) {

	cases := []struct {
		name          string
		url           string
		shortCode     string
		expectedError error
		wantErr       bool
	}{
		{"Para um link valido gerar um codigo valido", "www.google.com/sucesso", "", nil, false},
		{"Para um link invalido gerar um erro", "batata.batata", "", domain.ErrLinkInvalid, true},
		{"Para uma falha ao salvar, gerar um erro", "www.google.com/error", "", nil, true},
	}

	for _, tc := range cases {
		mockedURLChecker := &mockURLChecker{
			IsURLValidFn: func(ctx context.Context, url string) bool {
				if url == "www.google.com/sucesso" || url == "www.google.com/error" {
					return true
				}
				return false
			},
		}

		mockedRepository := &mockLinkRepository{
			SaveFn: func(ctx context.Context, link domain.Link) error {
				if link.URL == "www.google.com/sucesso" {
					return nil
				}
				return errors.New("erro ao salvar")
			},
		}

		shorten := usecase.NewShorten(mockedRepository, mockedURLChecker)
		t.Run(tc.name, func(t *testing.T) {
			shortCode, err := shorten.ShortenURL(context.Background(), tc.url, 0)
			if tc.wantErr {
				require.Error(t, err)
				if tc.expectedError != nil {
					assert.Equal(t, tc.expectedError, err)
				}
				return
			}

			require.NoError(t, err)
			assert.NotEmpty(t, shortCode.ShortCode)
			assert.Equal(t, tc.url, shortCode.URL)
		})
	}
}
