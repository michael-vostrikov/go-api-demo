package httpx

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"

	"go-demo/internal/domain"
)

var validate = newValidator()

func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())

	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})

	return v
}

func validateStruct(dto any) error {
	err := validate.Struct(dto)
	if err == nil {
		return nil
	}

	var fieldErrs validator.ValidationErrors
	if !errors.As(err, &fieldErrs) {
		return fmt.Errorf("validate %T: %w", dto, err)
	}

	var result domain.ValidationError
	for _, fieldErr := range fieldErrs {
		result.Add(fieldErr.Field(), validationMessage(fieldErr))
	}

	return result.Err()
}

func validationMessage(err validator.FieldError) string {
	isString := err.Kind() == reflect.String

	switch err.Tag() {
	case "required":
		return "Must be set"
	case "min":
		if isString {
			return fmt.Sprintf("Length must be at least %s", err.Param())
		}
		return fmt.Sprintf("Must be at least %s", err.Param())
	case "max":
		if isString {
			return fmt.Sprintf("Length must be at most %s", err.Param())
		}
		return fmt.Sprintf("Must be at most %s", err.Param())
	default:
		return fmt.Sprintf("Failed on the %q rule", err.Tag())
	}
}
