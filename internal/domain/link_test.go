package domain_test

import (
	"testing"
	"time"

	"github.com/andretop97/url_shortener/internal/domain"
	"github.com/stretchr/testify/assert"
)

func TestLink_IsExpired(t *testing.T) {

	var cases = []struct {
		name    string
		link    domain.Link
		expired bool
	}{
		{"link sem expiração nunca expira", domain.Link{}, false},
		{"link com expiração futura não está expirado", domain.Link{
			ExpiredAt: time.Now().Add(24 * time.Hour),
		}, false},
		{"link com expiração passada está expirado", domain.Link{
			ExpiredAt: time.Now().Add(-24 * time.Hour),
		}, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			isLinkExpired := tc.link.IsExpired()
			assert.Equal(t, tc.expired, isLinkExpired, "Era esperado resultado %v e foi obtido resultado %v", tc.expired, isLinkExpired)
		})
	}
}
