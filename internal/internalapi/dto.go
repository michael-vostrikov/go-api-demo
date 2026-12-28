package internalapi

import (
	"time"

	"go-demo/internal/domain"
)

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
