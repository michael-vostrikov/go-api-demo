package userapi

import (
	"context"
	"errors"
	"testing"
	"time"

	"go-demo/internal/domain"
)

func TestSaveStoresAndDeletesChange(t *testing.T) {
	ctx := t.Context()
	products := newFakeProducts(domain.Product{ID: 1, UserID: 1, Name: "Name"})
	service := NewProductService(fakeTx{}, products, &fakeReviews{})

	saved, err := service.Save(ctx, 1, 1, domain.ProductContent{Name: "New name"})
	if err != nil {
		t.Fatal(err)
	}
	if saved.Name != "New name" {
		t.Errorf("got name %q", saved.Name)
	}
	if products.products[1].Name != "Name" {
		t.Error("product must not be changed before review")
	}
	if got := products.changes[1].FieldValues.Name; got != domain.Some("New name") {
		t.Errorf("got change %+v", got)
	}

	if _, err := service.Save(ctx, 1, 1, domain.ProductContent{Name: "Name"}); err != nil {
		t.Fatal(err)
	}
	if len(products.changes) != 0 {
		t.Errorf("change is not deleted: %+v", products.changes)
	}
}

func TestSaveErrors(t *testing.T) {
	products := newFakeProducts(
		domain.Product{ID: 1, UserID: 1, Status: domain.ProductStatusOnReview},
		domain.Product{ID: 2, UserID: 2},
	)
	service := NewProductService(fakeTx{}, products, &fakeReviews{})

	var validationErr *domain.ValidationError
	if _, err := service.Save(t.Context(), 1, 1, domain.ProductContent{}); !errors.As(err, &validationErr) {
		t.Errorf("on review: got %v", err)
	}
	if _, err := service.Save(t.Context(), 1, 2, domain.ProductContent{}); !errors.Is(err, domain.ErrAccessDenied) {
		t.Errorf("another user: got %v", err)
	}
	if _, err := service.Save(t.Context(), 1, 3, domain.ProductContent{}); !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("unknown product: got %v", err)
	}
}

type clientFunc func() error

func (f clientFunc) Send(context.Context, domain.Review) error { return f() }

func TestReviewSender(t *testing.T) {
	reviews := &fakeReviews{reviews: map[int]domain.Review{1: {ID: 1, Status: domain.ReviewStatusCreated}}}

	var sendErr error
	calls := 0
	sender := NewReviewSender(fakeTx{}, reviews, clientFunc(func() error { calls++; return sendErr }), time.Second)

	sendErr = errors.New("system is not available")
	sender.sendAll(t.Context())
	if got := reviews.reviews[1].Status; got != domain.ReviewStatusCreated {
		t.Errorf("status after failure: %s", got)
	}

	sendErr = nil
	sender.sendAll(t.Context())
	if got := reviews.reviews[1].Status; got != domain.ReviewStatusSent {
		t.Errorf("status after success: %s", got)
	}

	sender.sendAll(t.Context())
	if calls != 2 {
		t.Errorf("got %d calls, want 2", calls)
	}
}
