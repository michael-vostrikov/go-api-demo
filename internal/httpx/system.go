package httpx

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/swaggest/swgui/v5emb"
)

type Pinger interface {
	Ping(ctx context.Context) error
}

func RegisterHealth(mux *http.ServeMux, db Pinger) {
	mux.HandleFunc("GET /health/live", func(w http.ResponseWriter, r *http.Request) {
		WriteJSON(w, r, http.StatusOK, map[string]string{"status": "UP"})
	})

	mux.HandleFunc("GET /health/ready", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			slog.WarnContext(ctx, "database is not available", "error", err)
			WriteJSON(w, r, http.StatusServiceUnavailable, map[string]string{"status": "DOWN"})
			return
		}
		WriteJSON(w, r, http.StatusOK, map[string]string{"status": "UP"})
	})
}

func RegisterSwagger(mux *http.ServeMux, title string, spec []byte) {
	mux.HandleFunc("GET /api-docs", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write(spec)
	})

	mux.Handle("GET /swagger-ui/", v5emb.New(title, "/api-docs", "/swagger-ui/"))
}
