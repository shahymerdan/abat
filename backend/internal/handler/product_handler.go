package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/user/fashion-shop/backend/internal/domain"
	"github.com/user/fashion-shop/backend/internal/service"
)

type productHandler struct {
	svc       *service.ProductService
	uploadDir string
}

func newProductHandler(svc *service.ProductService, uploadDir string) *productHandler {
	return &productHandler{svc: svc, uploadDir: uploadDir}
}

func (h *productHandler) list(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	page, _ := strconv.Atoi(q.Get("page"))
	priceMin, _ := strconv.ParseFloat(q.Get("price_min"), 64)
	priceMax, _ := strconv.ParseFloat(q.Get("price_max"), 64)

	filter := domain.ProductFilter{
		CategoryID: q.Get("category_id"),
		Size:       q.Get("size"),
		Color:      q.Get("color"),
		Sort:       q.Get("sort"),
		PriceMin:   priceMin,
		PriceMax:   priceMax,
		Page:       page,
		Limit:      20,
	}
	products, total, err := h.svc.List(r.Context(), filter)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "INTERNAL", err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]any{
		"products": products,
		"total":    total,
		"page":     filter.Page,
	})
}

func (h *productHandler) getBySlug(w http.ResponseWriter, r *http.Request) {
	slug := mux.Vars(r)["slug"]
	p, err := h.svc.GetBySlug(r.Context(), slug)
	if err != nil {
		respondError(w, http.StatusNotFound, "NOT_FOUND", "product not found")
		return
	}
	respondJSON(w, http.StatusOK, p)
}

func (h *productHandler) getByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	p, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, "NOT_FOUND", "product not found")
		return
	}
	respondJSON(w, http.StatusOK, p)
}

func (h *productHandler) create(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateProductRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid body")
		return
	}
	req.IsActive = true
	p, err := h.svc.Create(r.Context(), req)
	if err != nil {
		respondError(w, http.StatusUnprocessableEntity, "VALIDATION", err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, p)
}

func (h *productHandler) delete(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if err := h.svc.Delete(r.Context(), id); err != nil {
		respondError(w, http.StatusInternalServerError, "INTERNAL", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *productHandler) addVariant(w http.ResponseWriter, r *http.Request) {
	productID := mux.Vars(r)["id"]
	var req domain.CreateVariantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "BAD_REQUEST", "invalid body")
		return
	}
	v, err := h.svc.AddVariant(r.Context(), productID, req)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "INTERNAL", err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, v)
}

func (h *productHandler) deleteVariant(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if err := h.svc.DeleteVariant(r.Context(), id); err != nil {
		respondError(w, http.StatusInternalServerError, "INTERNAL", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *productHandler) uploadImage(w http.ResponseWriter, r *http.Request) {
	productID := mux.Vars(r)["id"]
	r.ParseMultipartForm(10 << 20) // 10MB

	file, header, err := r.FormFile("image")
	if err != nil {
		respondError(w, http.StatusBadRequest, "BAD_REQUEST", "image file required")
		return
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
		respondError(w, http.StatusBadRequest, "BAD_REQUEST", "only jpg, png, webp allowed")
		return
	}

	filename := uuid.New().String() + ext
	dst := filepath.Join(h.uploadDir, filename)

	if err := os.MkdirAll(h.uploadDir, 0755); err != nil {
		respondError(w, http.StatusInternalServerError, "INTERNAL", "could not create upload dir")
		return
	}

	out, err := os.Create(dst)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "INTERNAL", "could not save file")
		return
	}
	defer out.Close()
	io.Copy(out, file)

	url := fmt.Sprintf("/uploads/%s", filename)
	isPrimary := r.FormValue("is_primary") == "true"

	img, err := h.svc.AddImage(r.Context(), productID, url, isPrimary)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "INTERNAL", err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, img)
}

func (h *productHandler) deleteImage(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if err := h.svc.DeleteImage(r.Context(), id); err != nil {
		respondError(w, http.StatusInternalServerError, "INTERNAL", err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
