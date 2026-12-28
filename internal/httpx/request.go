package httpx

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"go-demo/internal/domain"
)

const maxBodySize = 1 << 20

func DecodeAndValidate[T any](w http.ResponseWriter, r *http.Request) (T, error) {
	var dto T

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodySize))
	if err := decoder.Decode(&dto); err != nil {
		return dto, decodeError(err)
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return dto, &Error{Status: http.StatusBadRequest, Message: "Request body must contain a single JSON object"}
	}

	return dto, validateStruct(dto)
}

func decodeError(err error) error {
	var (
		typeErr *json.UnmarshalTypeError
		sizeErr *http.MaxBytesError
	)

	switch {
	case errors.As(err, &typeErr) && typeErr.Field != "":
		return domain.NewValidationError(typeErr.Field, "Invalid type: "+typeErr.Value)
	case errors.As(err, &sizeErr):
		return &Error{Status: http.StatusRequestEntityTooLarge, Message: "Request body is too large"}
	case errors.Is(err, io.EOF):
		return &Error{Status: http.StatusBadRequest, Message: "Request body is empty"}
	default:
		return &Error{Status: http.StatusBadRequest, Message: "Request body is not valid JSON"}
	}
}

func QueryID(r *http.Request, name string) (int, error) {
	value := r.URL.Query().Get(name)
	if value == "" {
		return 0, domain.NewValidationError(name, "Must be set")
	}

	id, err := strconv.ParseInt(value, 10, 32)
	if err != nil || id < 1 {
		return 0, domain.NewValidationError(name, "Must be a positive integer")
	}

	return int(id), nil
}

func WriteJSON(w http.ResponseWriter, r *http.Request, status int, value any) {
	body, err := json.Marshal(value)
	if err != nil {
		slog.ErrorContext(r.Context(), "encode response", "error", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if _, err := w.Write(body); err != nil {
		slog.DebugContext(r.Context(), "write response", "error", err)
	}
}
