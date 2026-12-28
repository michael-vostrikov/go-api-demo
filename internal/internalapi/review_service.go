package internalapi

import (
	"context"
	"fmt"
	"time"

	"go-demo/internal/domain"
)

type transactor interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type productRepository interface {
	GetForUpdate(ctx context.Context, id int) (domain.Product, error)
	Update(ctx context.Context, product domain.Product) error
	DeleteChange(ctx context.Context, productID int) error
}

type reviewRepository interface {
	GetForUpdate(ctx context.Context, id int) (domain.Review, error)
	UpdateStatus(ctx context.Context, review domain.Review) error
}

type ReviewService struct {
	tx       transactor
	products productRepository
	reviews  reviewRepository
}

func NewReviewService(tx transactor, products productRepository, reviews reviewRepository) *ReviewService {
	return &ReviewService{tx: tx, products: products, reviews: reviews}
}

func (s *ReviewService) Accept(ctx context.Context, reviewID int) (domain.Review, error) {
	return s.process(ctx, reviewID, domain.ReviewStatusAccepted,
		func(product domain.Product, review domain.Review) domain.Product {
			product = review.FieldValues.ApplyTo(product)
			product.Status = domain.ProductStatusPublished
			return product
		},
	)
}

func (s *ReviewService) Decline(ctx context.Context, reviewID int) (domain.Review, error) {
	return s.process(ctx, reviewID, domain.ReviewStatusDeclined,
		func(product domain.Product, _ domain.Review) domain.Product {
			product.Status = domain.ProductStatusHidden
			return product
		},
	)
}

func (s *ReviewService) process(
	ctx context.Context,
	reviewID int,
	status domain.ReviewStatus,
	updateProduct func(domain.Product, domain.Review) domain.Product,
) (domain.Review, error) {
	var review domain.Review

	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		var err error

		review, err = s.reviews.GetForUpdate(ctx, reviewID)
		if err != nil {
			return err
		}
		if err := review.ValidateProcess(); err != nil {
			return err
		}

		product, err := s.products.GetForUpdate(ctx, review.ProductID)
		if err != nil {
			return fmt.Errorf("product %d of review %d: %v", review.ProductID, reviewID, err)
		}

		now := time.Now().UTC()
		review.Status = status
		review.ProcessedAt = &now
		if err := s.reviews.UpdateStatus(ctx, review); err != nil {
			return err
		}

		if err := s.products.Update(ctx, updateProduct(product, review)); err != nil {
			return err
		}
		return s.products.DeleteChange(ctx, product.ID)
	})
	if err != nil {
		return domain.Review{}, err
	}

	return review, nil
}
