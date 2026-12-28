package internalapi

import (
	"context"
	_ "embed"
	"net/http"

	"go-demo/internal/domain"
	"go-demo/internal/httpx"
)

//go:embed openapi.yaml
var openAPISpec []byte

func NewRouter(reviews *ReviewService, db httpx.Pinger, apiKey string) http.Handler {
	api := http.NewServeMux()
	api.Handle("POST /review/accept", reviewAction(reviews.Accept))
	api.Handle("POST /review/decline", reviewAction(reviews.Decline))

	root := http.NewServeMux()
	httpx.RegisterHealth(root, db)
	httpx.RegisterSwagger(root, "Internal API", openAPISpec)
	root.Handle("/", httpx.Chain(api, allowCORS, requireAPIKey(apiKey)))

	return httpx.LogRequests(root)
}

func reviewAction(action func(ctx context.Context, reviewID int) (domain.Review, error)) http.Handler {
	return httpx.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
		id, err := httpx.QueryID(r, "id")
		if err != nil {
			return err
		}

		review, err := action(r.Context(), id)
		if err != nil {
			return err
		}

		httpx.WriteJSON(w, r, http.StatusOK, newReviewResponse(review))
		return nil
	})
}
