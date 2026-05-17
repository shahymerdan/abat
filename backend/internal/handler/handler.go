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

	// services
	catSvc := service.NewCategoryService(catRepo)
	authSvc := service.NewAuthService(userRepo, h.cfg.JWTSecret, h.cfg.JWTRefreshSecret)

	// handlers
	catH := newCategoryHandler(catSvc)
	authH := newAuthHandler(authSvc)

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

	// admin routes
	admin := r.PathPrefix("/v1/admin").Subrouter()
	admin.Use(middleware.Auth(h.cfg.JWTSecret))
	admin.Use(middleware.AdminOnly)
	admin.HandleFunc("/categories", catH.create).Methods("POST")
	admin.HandleFunc("/categories/{id}", catH.delete).Methods("DELETE")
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
