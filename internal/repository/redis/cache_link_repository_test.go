package redis_test

import (
	"context"
	"errors"
	"log"
	"os"
	"testing"
	"time"

	"github.com/andretop97/url_shortener/internal/domain"
	cacheRepository "github.com/andretop97/url_shortener/internal/repository/redis"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"
)

var (
	cacheLinkRepository *cacheRepository.CacheLinkRepository
	redisClient         *redis.Client
)

func TestMain(m *testing.M) {
	ctx := context.Background()
	redisContainer, err := tcredis.Run(ctx,
		"redis:latest",
		tcredis.WithSnapshotting(10, 1),
		tcredis.WithLogLevel(tcredis.LogLevelVerbose),
	)

	defer func() {
		if err := testcontainers.TerminateContainer(redisContainer); err != nil {
			log.Fatalf("failed to terminate container: %s", err)
		}
	}()

	if err != nil {
		log.Fatalf("failed to start container: %s", err)
	}

	mockLinkRepository := mockLinkRepository{
		SaveFn: func(ctx context.Context, link domain.Link) error {
			if link.ShortCode == "valid" {
				return nil
			}

			return errors.New("Erro generico")
		},
		FindByShortCodeFn: func(ctx context.Context, shortCode string) (domain.Link, error) {
			if shortCode == "valid" {
				return domain.Link{
					Id:        uuid.New().String(),
					URL:       "www.teste.com/valid",
					ShortCode: "valid",
					Clicks:    0,
					CreatedAt: time.Now(),
					ExpiredAt: time.Now().Add(time.Hour * 1),
				}, nil
			}

			return domain.Link{}, errors.New("Erro generico")
		},
		IncrementClicksFn: func(ctx context.Context, link domain.Link) error {
			if link.ShortCode == "valid" {
				return nil
			}

			return errors.New("Erro generico")
		},
	}
	redisConnection, err := redisContainer.Endpoint(ctx, "")
	if err != nil {
		log.Fatalf("failed to recovery endpoint: %s", err)
	}

	redisClient = redis.NewClient(&redis.Options{
		Addr: redisConnection,
	})

	cacheLinkRepository = cacheRepository.NewCacheLinkRepository(&mockLinkRepository, redisClient)

	exitCode := m.Run()

	os.Exit(exitCode)

}

func Test_CacheLinkRepository_Save(t *testing.T) {
	cases := []struct {
		name    string
		link    domain.Link
		wantErr bool
	}{
		{"Link salvo com sucesso", domain.Link{
			Id:        uuid.New().String(),
			URL:       "www.teste.com/valid",
			ShortCode: "valid",
			Clicks:    0,
			CreatedAt: time.Now(),
			ExpiredAt: time.Now().Add(time.Hour * 1),
		}, false},
		{"Erro ao salvar link", domain.Link{
			Id:        uuid.New().String(),
			URL:       "www.teste.com/invalid",
			ShortCode: "invalid",
			Clicks:    0,
			CreatedAt: time.Now(),
			ExpiredAt: time.Now().Add(time.Hour * 1),
		}, true},
	}

	for _, tc := range cases {
		ctx := context.Background()
		t.Run(tc.name, func(t *testing.T) {
			err := cacheLinkRepository.Save(ctx, tc.link)

			if tc.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)

			link, err := cacheLinkRepository.FindByShortCode(ctx, tc.link.ShortCode)

			require.NoError(t, err)
			assert.NotEmpty(t, link)
		})
	}
}

func Test_CacheLinkRepository_FindByShortCode(t *testing.T) {
	cases := []struct {
		name     string
		link     domain.Link
		wantSave bool
		wantErr  bool
	}{
		{"Link salvo com sucesso", domain.Link{
			Id:        uuid.New().String(),
			URL:       "www.teste.com/valid",
			ShortCode: "valid",
			Clicks:    0,
			CreatedAt: time.Now(),
			ExpiredAt: time.Now().Add(time.Hour * 1),
		}, true, false},
		{"Erro ao salvar link", domain.Link{
			Id:        uuid.New().String(),
			URL:       "www.teste.com/invalid",
			ShortCode: "invalid",
			Clicks:    0,
			CreatedAt: time.Now(),
			ExpiredAt: time.Now().Add(time.Hour * 1),
		}, false, true},
	}

	for _, tc := range cases {
		ctx := context.Background()
		t.Run(tc.name, func(t *testing.T) {
			if tc.wantSave {
				err := cacheLinkRepository.Save(ctx, tc.link)
				require.NoError(t, err)
			}

			link, err := cacheLinkRepository.FindByShortCode(ctx, tc.link.ShortCode)

			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.NotEmpty(t, link)
			assert.Equal(t, tc.link.Id, link.Id)
		})
	}
}

func Test_CacheLinkRepository_IncrementClicks(t *testing.T) {
	cases := []struct {
		name     string
		link     domain.Link
		wantSave bool
		wantErr  bool
	}{
		{"Link salvo com sucesso", domain.Link{
			Id:        uuid.New().String(),
			URL:       "www.teste.com/valid",
			ShortCode: "valid",
			Clicks:    0,
			CreatedAt: time.Now(),
			ExpiredAt: time.Now().Add(time.Hour * 1),
		}, true, false},
		{"Erro ao salvar link", domain.Link{
			Id:        uuid.New().String(),
			URL:       "www.teste.com/invalid",
			ShortCode: "invalid",
			Clicks:    0,
			CreatedAt: time.Now(),
			ExpiredAt: time.Now().Add(time.Hour * 1),
		}, false, true},
	}

	for _, tc := range cases {
		ctx := context.Background()
		t.Run(tc.name, func(t *testing.T) {
			if tc.wantSave {
				err := cacheLinkRepository.Save(ctx, tc.link)
				require.NoError(t, err)
			}
			err := cacheLinkRepository.IncrementClicks(ctx, tc.link)

			if tc.wantErr {
				require.Error(t, err)
				return
			}

			_, err = cacheLinkRepository.FindByShortCode(ctx, tc.link.ShortCode)
			require.NoError(t, err)

			result, err := redisClient.Get(ctx, tc.link.ShortCode).Result()
			assert.Equal(t, redis.Nil, err)
			assert.Empty(t, result)
		})
	}
}
