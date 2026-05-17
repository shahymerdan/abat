package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/user/fashion-shop/backend/internal/domain"
	"github.com/user/fashion-shop/backend/internal/service"
)

type authHandler struct {
	svc *service.AuthService
}

func newAuthHandler(svc *service.AuthService) *authHandler {
	return &authHandler{svc: svc}
}

func (h *authHandler) register(w http.ResponseWriter, r *http.Request) {
	var req domain.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid body")
		return
	}
	resp, err := h.svc.Register(r.Context(), req)
	if errors.Is(err, domain.ErrConflict) {
		respondError(w, http.StatusConflict, "CONFLICT", "email already registered")
		return
	}
	if errors.Is(err, domain.ErrValidation) {
		respondError(w, http.StatusUnprocessableEntity, "VALIDATION", "email and password required")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "INTERNAL", err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, resp)
}

func (h *authHandler) login(w http.ResponseWriter, r *http.Request) {
	var req domain.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid body")
		return
	}
	resp, err := h.svc.Login(r.Context(), req)
	if errors.Is(err, domain.ErrNotFound) {
		respondError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "invalid email or password")
		return
	}
	if err != nil {
		respondError(w, http.StatusInternalServerError, "INTERNAL", err.Error())
		return
	}
	respondJSON(w, http.StatusOK, resp)
}
