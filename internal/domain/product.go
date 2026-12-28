package domain

import (
	"time"
	"unicode/utf8"
)

const minDescriptionLength = 20

type ProductStatus string

const (
	ProductStatusHidden    ProductStatus = "HIDDEN"
	ProductStatusOnReview  ProductStatus = "ON_REVIEW"
	ProductStatusPublished ProductStatus = "PUBLISHED"
)

type Product struct {
	ID          int
	UserID      int
	CategoryID  *int
	Name        string
	Description string
	Status      ProductStatus
	CreatedAt   time.Time
}

type ProductContent struct {
	CategoryID  *int
	Name        string
	Description string
}

type ProductFieldValues struct {
	CategoryID  Optional[*int]   `json:"categoryId,omitzero"`
	Name        Optional[string] `json:"name,omitzero"`
	Description Optional[string] `json:"description,omitzero"`
}

func (v ProductFieldValues) IsEmpty() bool {
	return !v.CategoryID.Set && !v.Name.Set && !v.Description.Set
}

type ProductChange struct {
	ProductID   int
	FieldValues ProductFieldValues
}

func (p Product) Diff(content ProductContent) ProductFieldValues {
	var values ProductFieldValues

	if !equalPtr(p.CategoryID, content.CategoryID) {
		values.CategoryID = Some(content.CategoryID)
	}
	if p.Name != content.Name {
		values.Name = Some(content.Name)
	}
	if p.Description != content.Description {
		values.Description = Some(content.Description)
	}

	return values
}

func (p Product) WithChanges(values ProductFieldValues) Product {
	if values.CategoryID.Set {
		p.CategoryID = values.CategoryID.Value
	}
	if values.Name.Set {
		p.Name = values.Name.Value
	}
	if values.Description.Set {
		p.Description = values.Description.Value
	}

	return p
}

func (p Product) ValidateEdit() error {
	if p.Status == ProductStatusOnReview {
		return NewValidationError("status", "Product is on review")
	}
	return nil
}

func (p Product) ValidateSendForReview(values ProductFieldValues) error {
	if values.IsEmpty() {
		return NewValidationError("id", "No changes to send")
	}
	if p.Status == ProductStatusOnReview {
		return NewValidationError("status", "Product is already on review")
	}

	changed := p.WithChanges(values)

	var errs ValidationError
	if changed.CategoryID == nil {
		errs.Add("categoryId", "Category is not set")
	}
	if changed.Name == "" {
		errs.Add("name", "Name is not set")
	}
	if changed.Description == "" {
		errs.Add("description", "Description is not set")
	} else if utf8.RuneCountInString(changed.Description) < minDescriptionLength {
		errs.Add("description", "Description is too small")
	}

	return errs.Err()
}

func equalPtr[T comparable](a, b *T) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}
