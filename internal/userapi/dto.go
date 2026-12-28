package userapi

import (
	"time"

	"go-demo/internal/domain"
)

type CreateProductRequest struct {
	Name string `json:"name" validate:"required,max=100"`
}

type SaveProductRequest struct {
	CategoryID  *int    `json:"categoryId" validate:"omitnil,min=1,max=2147483647"`
	Name        string  `json:"name" validate:"required,max=100"`
	Description *string `json:"description" validate:"required,max=2000"`
}

func (r SaveProductRequest) toContent() domain.ProductContent {
	return domain.ProductContent{
		CategoryID:  r.CategoryID,
		Name:        r.Name,
		Description: *r.Description,
	}
}

type ProductResponse struct {
	ID          int                  `json:"id"`
	UserID      int                  `json:"userId"`
	CategoryID  *int                 `json:"categoryId"`
	Name        string               `json:"name"`
	Description string               `json:"description"`
	Status      domain.ProductStatus `json:"status"`
	CreatedAt   time.Time            `json:"createdAt"`
}

func newProductResponse(p domain.Product) ProductResponse {
	return ProductResponse{
		ID:          p.ID,
		UserID:      p.UserID,
		CategoryID:  p.CategoryID,
		Name:        p.Name,
		Description: p.Description,
		Status:      p.Status,
		CreatedAt:   p.CreatedAt.UTC(),
	}
}

type ReviewResponse struct {
	ID          int                      `json:"id"`
	UserID      int                      `json:"userId"`
	ProductID   int                      `json:"productId"`
	Status      domain.ReviewStatus      `json:"status"`
	CreatedAt   time.Time                `json:"createdAt"`
	ProcessedAt *time.Time               `json:"processedAt"`
	FieldValues domain.ReviewFieldValues `json:"fieldValues"`
}

func newReviewResponse(r domain.Review) ReviewResponse {
	return ReviewResponse{
		ID:          r.ID,
		UserID:      r.UserID,
		ProductID:   r.ProductID,
		Status:      r.Status,
		CreatedAt:   r.CreatedAt.UTC(),
		ProcessedAt: r.ProcessedAt,
		FieldValues: r.FieldValues,
	}
}
