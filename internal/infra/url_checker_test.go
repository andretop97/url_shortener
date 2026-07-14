package infra_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/andretop97/url_shortener/internal/infra"
	"github.com/stretchr/testify/assert"
)

func TestURLChecker_IsURLValid(t *testing.T) {
	server := httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/valid" {
				w.WriteHeader(http.StatusOK)
			}
			if r.URL.Path == "/invalid" {
				w.WriteHeader(http.StatusBadRequest)
			}
			if r.URL.Path == "/404" {
				w.WriteHeader(http.StatusNotFound)
			}
			if r.URL.Path == "/500" {
				w.WriteHeader(http.StatusInternalServerError)
			}

		}),
	)

	cases := []struct {
		name      string
		url       string
		wantValid bool
	}{
		{
			name:      "Valid URL",
			url:       server.URL + "/valid",
			wantValid: true,
		},
		{
			name:      "Invalid URL",
			url:       server.URL + "/invalid",
			wantValid: false,
		},
		{
			name:      "URL with 404 status",
			url:       server.URL + "/404",
			wantValid: false,
		},
		{
			name:      "URL with 500 status",
			url:       server.URL + "/500",
			wantValid: false,
		},
	}

	urlChecker := infra.NewURLChecker()

	defer server.Close()

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			valid := urlChecker.IsURLValid(ctx, tc.url)
			assert.Equal(t, tc.wantValid, valid)
		})
	}
}
