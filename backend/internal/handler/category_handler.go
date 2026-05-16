package handler

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/user/fashion-shop/backend/internal/domain"
	"github.com/user/fashion-shop/backend/internal/service"
)

type categoryHandler struct {
	svc *service.CategoryService
}

func newCategoryHandler(svc *service.CategoryService) *categoryHandler {
	return &categoryHandler{svc: svc}
}

func (h *categoryHandler) list(w http.ResponseWriter, r *http.Request) {
	cats, err := h.svc.List(r.Context())
	if err != nil {
		respondError(w, http.StatusInternalServerError, "INTERNAL", err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{"categories": cats})
}

func (h *categoryHandler) create(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid body")
		return
	}
	cat, err := h.svc.Create(r.Context(), req)
	if err != nil {
		respondError(w, http.StatusUnprocessableEntity, "VALIDATION", err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, cat)
}

func (h *categoryHandler) delete(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if err := h.svc.Delete(r.Context(), id); err != nil {
		respondError(w, http.StatusInternalServerError, "INTERNAL", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
