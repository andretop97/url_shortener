package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/andretop97/url_shortener/internal/domain"
	"github.com/go-chi/chi/v5"
)

type LinkShortener interface {
	ShortenURL(ctx context.Context, url string, expiry time.Duration) (domain.Link, error)
}

type LinkResolver interface {
	GetUrlByShortCode(ctx context.Context, shortCode string) (*domain.Link, error)
}

type LinkHandler struct {
	linkShortener LinkShortener
	linkResolver  LinkResolver
}

type CreateLinkDTo struct {
	Url string `json:"url"`
}

func NewLinkHandler(linkShortener LinkShortener, linkResolver LinkResolver) *LinkHandler {
	return &LinkHandler{
		linkShortener: linkShortener,
		linkResolver:  linkResolver,
	}
}

func (l *LinkHandler) PostLink(w http.ResponseWriter, r *http.Request) {
	var url CreateLinkDTo
	err := json.NewDecoder(r.Body).Decode(&url)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	if url.Url == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	var exp time.Duration

	link, err := l.linkShortener.ShortenURL(r.Context(), url.Url, exp)
	if err != nil {
		if errors.Is(err, domain.ErrLinkInvalid) {
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(link)
}

func (l *LinkHandler) RedirectByShortCode(w http.ResponseWriter, r *http.Request) {
	shortCode := chi.URLParam(r, "shortCode")

	if shortCode == "" {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	link, err := l.linkResolver.GetUrlByShortCode(r.Context(), shortCode)
	if err != nil {

		if errors.Is(err, domain.ErrLinkExpired) {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		if errors.Is(err, domain.ErrLinkNotFound) {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		if errors.Is(err, domain.ErrLinkInvalid) {
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, link.URL, http.StatusMovedPermanently)
}
