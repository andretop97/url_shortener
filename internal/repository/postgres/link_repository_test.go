package postgres_test

import (
	"context"
	"log"
	"os"
	"testing"
	"time"

	"github.com/andretop97/url_shortener/internal/domain"
	pgRepository "github.com/andretop97/url_shortener/internal/repository/postgres"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
)

var (
	linkRepository *pgRepository.LinkRepository
)

func TestMain(m *testing.M) {
	ctx := context.Background()

	dbName := "users"
	dbUser := "user"
	dbPassword := "password"

	postgresContainer, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase(dbName),
		postgres.WithUsername(dbUser),
		postgres.WithPassword(dbPassword),
		postgres.BasicWaitStrategies(),
	)

	if err != nil {
		log.Fatalf("Failed to start PostgreSQL container: %v", err)
	}

	dbConnectionString, err := postgresContainer.ConnectionString(ctx)

	if err != nil {
		log.Fatalf("Failed to get database connection string: %v", err)
	}

	migrationDir := "file://../../../migrations"

	if err := pgRepository.MigrateDatabase(dbConnectionString+"sslmode=disable", migrationDir); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	pool, err := pgxpool.New(ctx, dbConnectionString)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	linkRepository = pgRepository.NewLinkRepository(pool)

	exitCode := m.Run()

	if err := testcontainers.TerminateContainer(postgresContainer); err != nil {
		log.Printf("failed to terminate container: %s", err)
	}

	os.Exit(exitCode)
}

func TestLinkRepository_SaveAndFindByShortCode(t *testing.T) {

	cases := []struct {
		name     string
		link     domain.Link
		saveLink bool
		wantErr  error
	}{
		{
			name: "Valid link",
			link: domain.Link{
				Id:        uuid.New().String(),
				URL:       "https://example.com",
				ShortCode: "abc123",
				Clicks:    0,
				CreatedAt: time.Now(),
				ExpiredAt: time.Now().Add(24 * time.Hour),
			},
			saveLink: true,
			wantErr:  nil,
		},
		{
			name: "Link with existing short code",
			link: domain.Link{
				Id:        uuid.New().String(),
				URL:       "https://example.com",
				ShortCode: "ghi789",
				Clicks:    0,
				CreatedAt: time.Now(),
				ExpiredAt: time.Now().Add(24 * time.Hour),
			},
			saveLink: true,
			wantErr:  nil,
		},
		{
			name: "Link not found",
			link: domain.Link{
				Id:        uuid.New().String(),
				URL:       "https://example.com",
				ShortCode: "notfound",
				Clicks:    0,
				CreatedAt: time.Now(),
				ExpiredAt: time.Now().Add(24 * time.Hour),
			},
			saveLink: false,
			wantErr:  domain.ErrLinkNotFound,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()

			if !tc.saveLink {
				_, err := linkRepository.FindByShortCode(ctx, tc.link.ShortCode)
				require.Error(t, err)
				assert.Equal(t, tc.wantErr, err)
				return
			}

			err := linkRepository.Save(ctx, tc.link)
			require.NoError(t, err)

			foundLink, err := linkRepository.FindByShortCode(ctx, tc.link.ShortCode)
			require.NoError(t, err)

			assert.Equal(t, tc.link.Id, foundLink.Id)
		})
	}
}

func TestLinkRepository_IncrementClicks(t *testing.T) {
	cases := []struct {
		name string
		link domain.Link
	}{
		{
			name: "Increment clicks",
			link: domain.Link{
				Id:        uuid.New().String(),
				URL:       "https://example.com",
				ShortCode: "def456",
				Clicks:    0,
				CreatedAt: time.Now(),
				ExpiredAt: time.Now().Add(24 * time.Hour),
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()

			err := linkRepository.Save(ctx, tc.link)
			require.NoError(t, err)

			err = linkRepository.IncrementClicks(ctx, tc.link)
			require.NoError(t, err)

			foundLink, err := linkRepository.FindByShortCode(ctx, tc.link.ShortCode)
			require.NoError(t, err)

			assert.Equal(t, tc.link.Clicks+1, foundLink.Clicks)
		})
	}
}
