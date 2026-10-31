// Package httpapi turns HTTP requests into shortener calls (ADR 0013).
package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/yugmarwaha/url-shortener/internal/shortener"
)

// maxBodyBytes caps POST bodies: a 2,048-char URL plus JSON fits easily.
const maxBodyBytes = 4 << 10

// Route names passed to Limit. They match the rate-limit rules (ADR 0015).
const (
	RouteShorten  = "shorten"
	RouteRedirect = "redirect"
)

// Limit wraps a route's handler, for example with a rate limiter. A nil Limit
// leaves handlers unwrapped.
type Limit func(route string, h http.Handler) http.Handler

// Routes registers the link endpoints on mux.
func Routes(mux *http.ServeMux, svc *shortener.Service, limit Limit) {
	if limit == nil {
		limit = func(_ string, h http.Handler) http.Handler { return h }
	}
	mux.Handle("POST /shorten", limit(RouteShorten, shorten(svc)))
	mux.Handle("GET /{code}", limit(RouteRedirect, redirect(svc)))
}

func shorten(svc *shortener.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			URL string `json:"url"`
		}
		r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "body must be JSON like {\"url\": \"https://...\"}")
			return
		}

		link, err := svc.Shorten(r.Context(), req.URL)
		switch {
		case errors.Is(err, shortener.ErrInvalidURL):
			writeError(w, http.StatusBadRequest, err.Error())
		case err != nil:
			slog.Error("shorten", "err", err)
			writeError(w, http.StatusInternalServerError, "internal error")
		default:
			writeJSON(w, http.StatusCreated, link)
		}
	}
}

func redirect(svc *shortener.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		longURL, err := svc.Resolve(r.Context(), r.PathValue("code"))
		switch {
		case errors.Is(err, shortener.ErrNotFound):
			writeError(w, http.StatusNotFound, "link not found")
		case err != nil:
			slog.Error("resolve", "err", err)
			writeError(w, http.StatusInternalServerError, "internal error")
		default:
			// 302, not 301, so every click reaches us (ADR 0004).
			http.Redirect(w, r, longURL, http.StatusFound)
		}
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
