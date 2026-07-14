package handler_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/andretop97/url_shortener/internal/domain"
	"github.com/andretop97/url_shortener/internal/handler"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

func Test_link_handler_PostLink(t *testing.T) {

	cases := []struct {
		name           string
		body           string
		expectedResult int
	}{
		{"Requisição com body valido", `{"url": "https://www.google.com/valid"}`, http.StatusCreated},
		{"Requisição com body invalido", `{"invalid": "invalid"}`, http.StatusBadRequest},
		{"Requisição com url invalida", `{"url": "https://www.google.com/"}`, http.StatusUnprocessableEntity},
		{"Teste para erro generico de dependencia", `{"url": "https://www.google.com/invalid"}`, http.StatusInternalServerError},
	}

	mockLinkResolver := mockLinkResolver{
		GetUrlByShortCodeFn: func(ctx context.Context, shortCode string) (*domain.Link, error) {
			return nil, domain.ErrLinkExpired
		},
	}

	mockLinkShortener := mockLinkShortener{
		ShortenUrlFn: func(ctx context.Context, url string, expiry time.Duration) (domain.Link, error) {

			if url == "https://www.google.com/valid" {
				return domain.Link{
					Id:        uuid.New().String(),
					URL:       url,
					ShortCode: "valid",
					Clicks:    0,
					CreatedAt: time.Now(),
					ExpiredAt: time.Now().Add(time.Hour * 1),
				}, nil
			}

			if url == "https://www.google.com/invalid" {
				return domain.Link{}, errors.New("Erro Generico de dependencia")
			}
			return domain.Link{}, domain.ErrLinkInvalid
		},
	}

	mockLinkHandler := handler.NewLinkHandler(&mockLinkShortener, &mockLinkResolver)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodPost, "/links", strings.NewReader(tc.body))
			response := httptest.NewRecorder()
			mockLinkHandler.PostLink(response, request)

			assert.Equal(t, response.Result().StatusCode, tc.expectedResult)
		})
	}
}

func Test_link_handler_RedirectByShortCode(t *testing.T) {

	cases := []struct {
		name           string
		shortCode      string
		expectedResult int
	}{
		{"Requisição com body valido", "valid", http.StatusMovedPermanently},
		{"Requisição com shortCode expirado", "expired", http.StatusNotFound},
		{"Requisição com body invalido", "invalid", http.StatusNotFound},
	}

	mockLinkResolver := mockLinkResolver{
		GetUrlByShortCodeFn: func(ctx context.Context, shortCode string) (*domain.Link, error) {
			if shortCode == "valid" {
				return &domain.Link{}, nil
			}
			if shortCode == "expired" {
				return nil, domain.ErrLinkExpired
			}
			return nil, domain.ErrLinkNotFound
		},
	}

	mockLinkShortener := mockLinkShortener{
		ShortenUrlFn: func(ctx context.Context, url string, expiry time.Duration) (domain.Link, error) {
			return domain.Link{}, domain.ErrLinkInvalid
		},
	}

	mockLinkHandler := handler.NewLinkHandler(&mockLinkShortener, &mockLinkResolver)

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {

			rctx := chi.NewRouteContext()
			rctx.URLParams.Add("shortCode", tc.shortCode)
			request := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
			request = request.WithContext(context.WithValue(request.Context(), chi.RouteCtxKey, rctx))
			response := httptest.NewRecorder()
			mockLinkHandler.RedirectByShortCode(response, request)
			assert.Equal(t, response.Result().StatusCode, tc.expectedResult)
		})
	}
}
