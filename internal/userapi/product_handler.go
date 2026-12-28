package userapi

import (
	"net/http"

	"go-demo/internal/httpx"
)

type productHandler struct {
	service *ProductService
}

func (h *productHandler) view(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.QueryID(r, "id")
	if err != nil {
		return err
	}

	product, err := h.service.View(r.Context(), currentUser(r.Context()).ID, id)
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, r, http.StatusOK, newProductResponse(product))
	return nil
}

func (h *productHandler) create(w http.ResponseWriter, r *http.Request) error {
	dto, err := httpx.DecodeAndValidate[CreateProductRequest](w, r)
	if err != nil {
		return err
	}

	product, err := h.service.Create(r.Context(), currentUser(r.Context()).ID, dto.Name)
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, r, http.StatusOK, newProductResponse(product))
	return nil
}

func (h *productHandler) save(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.QueryID(r, "id")
	if err != nil {
		return err
	}

	dto, err := httpx.DecodeAndValidate[SaveProductRequest](w, r)
	if err != nil {
		return err
	}

	product, err := h.service.Save(r.Context(), currentUser(r.Context()).ID, id, dto.toContent())
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, r, http.StatusOK, newProductResponse(product))
	return nil
}

func (h *productHandler) sendForReview(w http.ResponseWriter, r *http.Request) error {
	id, err := httpx.QueryID(r, "id")
	if err != nil {
		return err
	}

	review, err := h.service.SendForReview(r.Context(), currentUser(r.Context()).ID, id)
	if err != nil {
		return err
	}

	httpx.WriteJSON(w, r, http.StatusOK, newReviewResponse(review))
	return nil
}
