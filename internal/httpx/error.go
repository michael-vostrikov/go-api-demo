package httpx

import (
	"context"
	"errors"
	"log/slog"
	"net/http"

	"go-demo/internal/domain"
)

type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

type ErrorResponse struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
}

type HandlerFunc func(w http.ResponseWriter, r *http.Request) error

func (h HandlerFunc) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if err := h(w, r); err != nil {
		WriteError(w, r, err)
	}
}

func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	var (
		validationErr *domain.ValidationError
		httpErr       *Error
	)

	switch {
	case errors.As(err, &validationErr):
		WriteJSON(w, r, http.StatusBadRequest, validationErr.Fields)
	case errors.As(err, &httpErr):
		writeErrorResponse(w, r, httpErr.Status, httpErr.Message)
	case errors.Is(err, domain.ErrNotFound):
		writeErrorResponse(w, r, http.StatusNotFound, "Not Found")
	case errors.Is(err, domain.ErrAccessDenied):
		writeErrorResponse(w, r, http.StatusForbidden, "Access denied")
	case errors.Is(err, domain.ErrReviewNotSent):
		writeErrorResponse(w, r, http.StatusConflict, "Review is not sent yet")
	case errors.Is(err, domain.ErrReviewProcessed):
		writeErrorResponse(w, r, http.StatusConflict, "Review is already processed")
	case errors.Is(err, context.Canceled) && r.Context().Err() != nil:
	default:
		slog.ErrorContext(r.Context(), "request failed", "method", r.Method, "path", r.URL.Path, "error", err)
		writeErrorResponse(w, r, http.StatusInternalServerError, "Internal Server Error")
	}
}

func writeErrorResponse(w http.ResponseWriter, r *http.Request, status int, message string) {
	WriteJSON(w, r, status, ErrorResponse{Status: status, Message: message})
}
