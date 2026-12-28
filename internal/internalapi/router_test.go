package internalapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"go-demo/internal/domain"
)

type fakeStore struct {
	product       domain.Product
	review        domain.Review
	changeDeleted bool
}

func (*fakeStore) InTx(ctx context.Context, fn func(ctx context.Context) error) error { return fn(ctx) }

func (*fakeStore) Ping(context.Context) error { return nil }

type fakeProducts struct{ *fakeStore }

func (f fakeProducts) GetForUpdate(context.Context, int) (domain.Product, error) {
	return f.product, nil
}

func (f fakeProducts) Update(_ context.Context, p domain.Product) error {
	f.product = p
	return nil
}

func (f fakeProducts) DeleteChange(context.Context, int) error {
	f.changeDeleted = true
	return nil
}

type fakeReviews struct{ *fakeStore }

func (f fakeReviews) GetForUpdate(_ context.Context, id int) (domain.Review, error) {
	if id != f.review.ID {
		return domain.Review{}, domain.ErrNotFound
	}
	return f.review, nil
}

func (f fakeReviews) UpdateStatus(_ context.Context, r domain.Review) error {
	f.review = r
	return nil
}

func newTestRouter(status domain.ReviewStatus) (*fakeStore, http.Handler) {
	store := &fakeStore{
		product: domain.Product{ID: 1, Name: "Old", Status: domain.ProductStatusOnReview},
		review: domain.Review{ID: 1, ProductID: 1, Status: status, FieldValues: domain.ReviewFieldValues{
			Name: &domain.FieldChange[string]{New: "New", Old: "Old"},
		}},
	}
	service := NewReviewService(store, fakeProducts{store}, fakeReviews{store})

	return store, NewRouter(service, store, "secret")
}

func post(t *testing.T, router http.Handler, path, apiKey string) int {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, nil)
	req.Header.Set(apiKeyHeader, apiKey)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	return resp.Code
}

func TestProcessReview(t *testing.T) {
	tests := map[string]struct {
		path          string
		name          string
		productStatus domain.ProductStatus
		reviewStatus  domain.ReviewStatus
	}{
		"accept":  {"/review/accept?id=1", "New", domain.ProductStatusPublished, domain.ReviewStatusAccepted},
		"decline": {"/review/decline?id=1", "Old", domain.ProductStatusHidden, domain.ReviewStatusDeclined},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			store, router := newTestRouter(domain.ReviewStatusSent)

			if status := post(t, router, tt.path, "secret"); status != http.StatusOK {
				t.Fatalf("got status %d", status)
			}
			if store.product.Name != tt.name || store.product.Status != tt.productStatus {
				t.Errorf("unexpected product: %+v", store.product)
			}
			if store.review.Status != tt.reviewStatus || store.review.ProcessedAt == nil {
				t.Errorf("unexpected review: %+v", store.review)
			}
			if !store.changeDeleted {
				t.Error("change is not deleted")
			}

			if status := post(t, router, tt.path, "secret"); status != http.StatusConflict {
				t.Errorf("second request: got status %d", status)
			}
		})
	}
}

func TestReviewErrors(t *testing.T) {
	_, router := newTestRouter(domain.ReviewStatusCreated)

	tests := map[string]struct {
		path, apiKey string
		want         int
	}{
		"no key":    {"/review/accept?id=1", "", http.StatusUnauthorized},
		"wrong key": {"/review/accept?id=1", "wrong", http.StatusUnauthorized},
		"not sent":  {"/review/accept?id=1", "secret", http.StatusConflict},
		"not found": {"/review/accept?id=2", "secret", http.StatusNotFound},
		"no id":     {"/review/accept", "secret", http.StatusBadRequest},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := post(t, router, tt.path, tt.apiKey); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCORSPreflight(t *testing.T) {
	_, router := newTestRouter(domain.ReviewStatusSent)

	req := httptest.NewRequestWithContext(t.Context(), http.MethodOptions, "/review/accept", nil)
	req.Header.Set("Origin", "http://127.0.0.1:8080")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusNoContent || resp.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("got %d %v", resp.Code, resp.Header())
	}
}
