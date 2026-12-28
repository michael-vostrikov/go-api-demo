package domain

import "time"

type ReviewStatus string

const (
	ReviewStatusCreated  ReviewStatus = "CREATED"
	ReviewStatusSent     ReviewStatus = "SENT"
	ReviewStatusAccepted ReviewStatus = "ACCEPTED"
	ReviewStatusDeclined ReviewStatus = "DECLINED"
)

type Review struct {
	ID          int
	UserID      int
	ProductID   int
	Status      ReviewStatus
	FieldValues ReviewFieldValues
	CreatedAt   time.Time
	ProcessedAt *time.Time
}

type FieldChange[T any] struct {
	New T `json:"new"`
	Old T `json:"old"`
}

type ReviewFieldValues struct {
	CategoryID  *FieldChange[*int]   `json:"categoryId,omitempty"`
	Name        *FieldChange[string] `json:"name,omitempty"`
	Description *FieldChange[string] `json:"description,omitempty"`
}

func NewReviewFieldValues(product Product, values ProductFieldValues) ReviewFieldValues {
	var result ReviewFieldValues

	if values.CategoryID.Set {
		result.CategoryID = &FieldChange[*int]{New: values.CategoryID.Value, Old: product.CategoryID}
	}
	if values.Name.Set {
		result.Name = &FieldChange[string]{New: values.Name.Value, Old: product.Name}
	}
	if values.Description.Set {
		result.Description = &FieldChange[string]{New: values.Description.Value, Old: product.Description}
	}

	return result
}

func (v ReviewFieldValues) ApplyTo(product Product) Product {
	if v.CategoryID != nil {
		product.CategoryID = v.CategoryID.New
	}
	if v.Name != nil {
		product.Name = v.Name.New
	}
	if v.Description != nil {
		product.Description = v.Description.New
	}

	return product
}

func (r Review) ValidateProcess() error {
	switch r.Status {
	case ReviewStatusSent:
		return nil
	case ReviewStatusCreated:
		return ErrReviewNotSent
	default:
		return ErrReviewProcessed
	}
}
