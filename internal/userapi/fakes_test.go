package userapi

import (
	"context"

	"go-demo/internal/domain"
)

type fakeTx struct{}

func (fakeTx) InTx(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

type fakeProducts struct {
	products map[int]domain.Product
	changes  map[int]domain.ProductChange
}

func newFakeProducts(products ...domain.Product) *fakeProducts {
	f := &fakeProducts{products: map[int]domain.Product{}, changes: map[int]domain.ProductChange{}}
	for _, p := range products {
		f.products[p.ID] = p
	}
	return f
}

func (f *fakeProducts) Get(_ context.Context, id int) (domain.Product, error) {
	p, ok := f.products[id]
	if !ok {
		return domain.Product{}, domain.ErrNotFound
	}
	return p, nil
}

func (f *fakeProducts) GetForUpdate(ctx context.Context, id int) (domain.Product, error) {
	return f.Get(ctx, id)
}

func (f *fakeProducts) Create(_ context.Context, p domain.Product) (domain.Product, error) {
	p.ID = len(f.products) + 1
	f.products[p.ID] = p
	return p, nil
}

func (f *fakeProducts) Update(_ context.Context, p domain.Product) error {
	f.products[p.ID] = p
	return nil
}

func (f *fakeProducts) CategoryExists(_ context.Context, id int) (bool, error) {
	return id <= 2, nil
}

func (f *fakeProducts) GetChange(_ context.Context, id int) (domain.ProductChange, error) {
	c, ok := f.changes[id]
	if !ok {
		return domain.ProductChange{}, domain.ErrNotFound
	}
	return c, nil
}

func (f *fakeProducts) SaveChange(_ context.Context, c domain.ProductChange) error {
	f.changes[c.ProductID] = c
	return nil
}

func (f *fakeProducts) DeleteChange(_ context.Context, id int) error {
	delete(f.changes, id)
	return nil
}

type fakeReviews struct {
	reviews map[int]domain.Review
}

func (f *fakeReviews) Create(_ context.Context, r domain.Review) (domain.Review, error) {
	r.ID = len(f.reviews) + 1
	f.reviews[r.ID] = r
	return r, nil
}

func (f *fakeReviews) ListIDsByStatus(_ context.Context, status domain.ReviewStatus, _ int) ([]int, error) {
	var ids []int
	for id, r := range f.reviews {
		if r.Status == status {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

func (f *fakeReviews) GetForUpdate(_ context.Context, id int) (domain.Review, error) {
	return f.reviews[id], nil
}

func (f *fakeReviews) UpdateStatus(_ context.Context, r domain.Review) error {
	f.reviews[r.ID] = r
	return nil
}

type fakeUsers struct{}

func (fakeUsers) GetByUsername(_ context.Context, username string) (domain.User, error) {
	if username != "user" {
		return domain.User{}, domain.ErrNotFound
	}
	return domain.User{ID: 1, Username: "user", PasswordHash: dummyHash}, nil
}

type fakePinger struct{}

func (fakePinger) Ping(context.Context) error { return nil }
