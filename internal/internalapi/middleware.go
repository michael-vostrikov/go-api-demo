package internalapi

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"

	"go-demo/internal/httpx"
)

const apiKeyHeader = "X-API-Key"

func requireAPIKey(apiKey string) httpx.Middleware {
	expected := sha256.Sum256([]byte(apiKey))

	return func(next http.Handler) http.Handler {
		return httpx.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
			actual := sha256.Sum256([]byte(r.Header.Get(apiKeyHeader)))
			if subtle.ConstantTimeCompare(expected[:], actual[:]) != 1 {
				return &httpx.Error{Status: http.StatusUnauthorized, Message: "Unauthorized"}
			}

			next.ServeHTTP(w, r)
			return nil
		})
	}
}

func allowCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")

		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
			w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, "+apiKeyHeader)
			w.Header().Set("Access-Control-Max-Age", "3600")
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
