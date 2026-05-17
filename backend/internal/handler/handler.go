package handler

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/user/fashion-shop/backend/internal/config"
	"github.com/user/fashion-shop/backend/internal/middleware"
	"github.com/user/fashion-shop/backend/internal/repository"
	"github.com/user/fashion-shop/backend/internal/service"
)

type Handler struct {
	db  *sql.DB
	cfg *config.Config
}

func New(db *sql.DB, cfg *config.Config) *Handler {
	return &Handler{db: db, cfg: cfg}
}

func (h *Handler) Register(r *mux.Router) {
	// repositories
	catRepo := repository.NewCategoryRepo(h.db)
	userRepo := repository.NewUserRepo(h.db)
	productRepo := repository.NewProductRepo(h.db)

	// services
	catSvc := service.NewCategoryService(catRepo)
	authSvc := service.NewAuthService(userRepo, h.cfg.JWTSecret, h.cfg.JWTRefreshSecret)
	productSvc := service.NewProductService(productRepo)

	// handlers
	catH := newCategoryHandler(catSvc)
	authH := newAuthHandler(authSvc)
	productH := newProductHandler(productSvc, h.cfg.UploadDir)

	// public routes
	api := r.PathPrefix("/v1").Subrouter()
	api.HandleFunc("/categories", catH.list).Methods("GET")
	api.HandleFunc("/categories/{slug}", func(w http.ResponseWriter, r *http.Request) {
		slug := mux.Vars(r)["slug"]
		cat, err := catSvc.GetBySlug(r.Context(), slug)
		if err != nil {
			respondError(w, http.StatusNotFound, "NOT_FOUND", "category not found")
			return
		}
		respondJSON(w, http.StatusOK, cat)
	}).Methods("GET")
	api.HandleFunc("/auth/register", authH.register).Methods("POST")
	api.HandleFunc("/auth/login", authH.login).Methods("POST")
	api.HandleFunc("/products", productH.list).Methods("GET")
	api.HandleFunc("/products/{slug}", productH.getBySlug).Methods("GET")

	// admin routes
	admin := r.PathPrefix("/v1/admin").Subrouter()
	admin.Use(middleware.Auth(h.cfg.JWTSecret))
	admin.Use(middleware.AdminOnly)
	admin.HandleFunc("/categories", catH.create).Methods("POST")
	admin.HandleFunc("/categories/{id}", catH.delete).Methods("DELETE")
	admin.HandleFunc("/products", productH.create).Methods("POST")
	admin.HandleFunc("/products/{id}", productH.getByID).Methods("GET")
	admin.HandleFunc("/products/{id}", productH.delete).Methods("DELETE")
	admin.HandleFunc("/products/{id}/variants", productH.addVariant).Methods("POST")
	admin.HandleFunc("/products/variants/{id}", productH.deleteVariant).Methods("DELETE")
	admin.HandleFunc("/products/{id}/images", productH.uploadImage).Methods("POST")
	admin.HandleFunc("/products/images/{id}", productH.deleteImage).Methods("DELETE")
}

func respondJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, status int, code, message string) {
	respondJSON(w, status, map[string]any{
		"error": map[string]string{"code": code, "message": message},
	})
}
