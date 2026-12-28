package domain

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestProductFieldValuesJSON(t *testing.T) {
	category := 2

	tests := map[string]struct {
		values ProductFieldValues
		json   string
	}{
		"empty":         {ProductFieldValues{}, `{}`},
		"null category": {ProductFieldValues{CategoryID: Some[*int](nil)}, `{"categoryId":null}`},
		"all fields": {
			ProductFieldValues{CategoryID: Some(&category), Name: Some("Name"), Description: Some("")},
			`{"categoryId":2,"name":"Name","description":""}`,
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			data, err := json.Marshal(tt.values)
			if err != nil {
				t.Fatal(err)
			}
			if string(data) != tt.json {
				t.Errorf("got %s, want %s", data, tt.json)
			}

			var decoded ProductFieldValues
			if err := json.Unmarshal(data, &decoded); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(decoded, tt.values) {
				t.Errorf("got %+v, want %+v", decoded, tt.values)
			}
		})
	}
}

func TestProductDiffAndWithChanges(t *testing.T) {
	oldCategory, sameCategory := 1, 1
	product := Product{ID: 1, CategoryID: &oldCategory, Name: "Name"}

	if diff := product.Diff(ProductContent{CategoryID: &sameCategory, Name: "Name"}); !diff.IsEmpty() {
		t.Errorf("same content: got %+v", diff)
	}

	diff := product.Diff(ProductContent{CategoryID: nil, Name: "New name"})
	if !diff.CategoryID.Set || !diff.Name.Set || diff.Description.Set {
		t.Errorf("unexpected diff: %+v", diff)
	}

	changed := product.WithChanges(diff)
	if changed.CategoryID != nil || changed.Name != "New name" {
		t.Errorf("unexpected product: %+v", changed)
	}
	if product.CategoryID == nil || product.Name != "Name" {
		t.Errorf("source product is modified: %+v", product)
	}
}

func TestProductValidateSendForReview(t *testing.T) {
	category := 1
	valid := Product{CategoryID: &category, Name: "Name", Status: ProductStatusHidden}
	onReview := valid
	onReview.Status = ProductStatusOnReview

	tests := map[string]struct {
		product Product
		values  ProductFieldValues
		want    map[string][]string
	}{
		"valid": {valid, ProductFieldValues{Description: Some(strings.Repeat("я", 20))}, nil},
		"no changes": {
			valid, ProductFieldValues{},
			map[string][]string{"id": {"No changes to send"}},
		},
		"on review": {
			onReview, ProductFieldValues{Name: Some("New")},
			map[string][]string{"status": {"Product is already on review"}},
		},
		"short description": {
			valid, ProductFieldValues{Description: Some(strings.Repeat("я", 19))},
			map[string][]string{"description": {"Description is too small"}},
		},
		"empty fields": {
			valid, ProductFieldValues{CategoryID: Some[*int](nil), Name: Some("")},
			map[string][]string{
				"categoryId":  {"Category is not set"},
				"name":        {"Name is not set"},
				"description": {"Description is not set"},
			},
		},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			err := tt.product.ValidateSendForReview(tt.values)
			if tt.want == nil {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				return
			}

			var validationErr *ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("got %v, want ValidationError", err)
			}
			if !reflect.DeepEqual(validationErr.Fields, tt.want) {
				t.Errorf("got %v, want %v", validationErr.Fields, tt.want)
			}
		})
	}
}
