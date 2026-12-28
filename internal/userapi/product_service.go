package userapi

import (
	"context"
	"errors"

	"go-demo/internal/domain"
)

type transactor interface {
	InTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type productRepository interface {
	Get(ctx context.Context, id int) (domain.Product, error)
	GetForUpdate(ctx context.Context, id int) (domain.Product, error)
	Create(ctx context.Context, product domain.Product) (domain.Product, error)
	Update(ctx context.Context, product domain.Product) error
	CategoryExists(ctx context.Context, id int) (bool, error)
	GetChange(ctx context.Context, productID int) (domain.ProductChange, error)
	SaveChange(ctx context.Context, change domain.ProductChange) error
	DeleteChange(ctx context.Context, productID int) error
}

type reviewCreator interface {
	Create(ctx context.Context, review domain.Review) (domain.Review, error)
}

type ProductService struct {
	tx       transactor
	products productRepository
	reviews  reviewCreator
}

func NewProductService(tx transactor, products productRepository, reviews reviewCreator) *ProductService {
	return &ProductService{tx: tx, products: products, reviews: reviews}
}

func (s *ProductService) Create(ctx context.Context, userID int, name string) (domain.Product, error) {
	return s.products.Create(ctx, domain.Product{
		UserID: userID,
		Name:   name,
		Status: domain.ProductStatusHidden,
	})
}

func (s *ProductService) View(ctx context.Context, userID, productID int) (domain.Product, error) {
	product, err := s.products.Get(ctx, productID)
	if err != nil {
		return domain.Product{}, err
	}
	if err := checkAccess(product, userID); err != nil {
		return domain.Product{}, err
	}

	values, err := s.changedValues(ctx, productID)
	if err != nil {
		return domain.Product{}, err
	}

	return product.WithChanges(values), nil
}

func (s *ProductService) Save(
	ctx context.Context, userID, productID int, content domain.ProductContent,
) (domain.Product, error) {
	var result domain.Product

	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		product, err := s.lockProduct(ctx, userID, productID)
		if err != nil {
			return err
		}
		if err := product.ValidateEdit(); err != nil {
			return err
		}
		if err := s.checkCategory(ctx, content.CategoryID); err != nil {
			return err
		}

		values := product.Diff(content)
		result = product.WithChanges(values)

		if values.IsEmpty() {
			return s.products.DeleteChange(ctx, productID)
		}
		return s.products.SaveChange(ctx, domain.ProductChange{ProductID: productID, FieldValues: values})
	})
	if err != nil {
		return domain.Product{}, err
	}

	return result, nil
}

func (s *ProductService) SendForReview(ctx context.Context, userID, productID int) (domain.Review, error) {
	var review domain.Review

	err := s.tx.InTx(ctx, func(ctx context.Context) error {
		product, err := s.lockProduct(ctx, userID, productID)
		if err != nil {
			return err
		}

		values, err := s.changedValues(ctx, productID)
		if err != nil {
			return err
		}
		if err := product.ValidateSendForReview(values); err != nil {
			return err
		}

		review, err = s.reviews.Create(ctx, domain.Review{
			UserID:      userID,
			ProductID:   productID,
			Status:      domain.ReviewStatusCreated,
			FieldValues: domain.NewReviewFieldValues(product, values),
		})
		if err != nil {
			return err
		}

		product.Status = domain.ProductStatusOnReview
		return s.products.Update(ctx, product)
	})
	if err != nil {
		return domain.Review{}, err
	}

	return review, nil
}

func (s *ProductService) lockProduct(ctx context.Context, userID, productID int) (domain.Product, error) {
	product, err := s.products.GetForUpdate(ctx, productID)
	if err != nil {
		return domain.Product{}, err
	}
	if err := checkAccess(product, userID); err != nil {
		return domain.Product{}, err
	}

	return product, nil
}

func (s *ProductService) changedValues(ctx context.Context, productID int) (domain.ProductFieldValues, error) {
	change, err := s.products.GetChange(ctx, productID)
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		return domain.ProductFieldValues{}, err
	}

	return change.FieldValues, nil
}

func (s *ProductService) checkCategory(ctx context.Context, categoryID *int) error {
	if categoryID == nil {
		return nil
	}

	exists, err := s.products.CategoryExists(ctx, *categoryID)
	if err != nil {
		return err
	}
	if !exists {
		return domain.NewValidationError("categoryId", "Category does not exist")
	}

	return nil
}

func checkAccess(product domain.Product, userID int) error {
	if product.UserID != userID {
		return domain.ErrAccessDenied
	}
	return nil
}
