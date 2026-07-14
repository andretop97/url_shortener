package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"

	"github.com/andretop97/url_shortener/internal/handler"
	"github.com/andretop97/url_shortener/internal/infra"
	repository "github.com/andretop97/url_shortener/internal/repository/postgres"
	cache "github.com/andretop97/url_shortener/internal/repository/redis"
	"github.com/andretop97/url_shortener/internal/usecase"
	"github.com/golang-migrate/migrate/v4"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {

	ctx := context.Background()

	databaseUrl := os.Getenv("DATABASE_URL")
	if databaseUrl == "" {
		slog.Error("Erro ao recuperar configurações do banco")
		return
	}

	pool, err := pgxpool.New(ctx, databaseUrl)
	if err != nil {
		slog.Error("Erro ao realziar a pool de conexões")
		return
	}

	linkRepository := repository.NewLinkRepository(pool)

	migrationDir := os.Getenv("MIGRATION_DIR")

	if migrationDir == "" {
		slog.Error("Erro ao recuperar configs das migrations")
		return
	}
	err = repository.MigrateDatabase(databaseUrl, migrationDir)
	if err != nil {
		if err != migrate.ErrNoChange {
			slog.Error("Erro ao realziar as migrações")
			return
		}
	}

	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		slog.Error("Erro ao recuperar configs do redis")
		return
	}
	redisClient := redis.NewClient(&redis.Options{
		Addr: redisAddr,
	})
	linkCache := cache.NewCacheLinkRepository(linkRepository, redisClient)
	urlChecker := infra.NewURLChecker()
	linkShortener := usecase.NewShorten(linkCache, urlChecker)
	linkResolver := usecase.NewResolver(linkCache)
	linkHandler := handler.NewLinkHandler(linkShortener, linkResolver)

	healcheckHandler := handler.NewHealthcheckHandler()

	router := handler.GetRoutes(linkHandler, healcheckHandler)

	port := os.Getenv("PORT")
	if port == "" {
		slog.Error("Erro ao recuperar porta de operação")
		return
	}

	err = http.ListenAndServe(":"+port, router)
	if err != nil {
		slog.Error("Falha ao conectar servidor")
	}
}
