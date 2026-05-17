package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/user/fashion-shop/backend/internal/domain"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	repo             domain.UserRepository
	jwtSecret        string
	jwtRefreshSecret string
}

func NewAuthService(repo domain.UserRepository, jwtSecret, jwtRefreshSecret string) *AuthService {
	return &AuthService{repo: repo, jwtSecret: jwtSecret, jwtRefreshSecret: jwtRefreshSecret}
}

func (s *AuthService) Register(ctx context.Context, req domain.RegisterRequest) (*domain.AuthResponse, error) {
	if req.Email == "" || req.Password == "" {
		return nil, domain.ErrValidation
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	user, err := s.repo.Create(ctx, req, string(hash))
	if err != nil {
		return nil, domain.ErrConflict
	}
	return s.buildAuthResponse(user)
}

func (s *AuthService) Login(ctx context.Context, req domain.LoginRequest) (*domain.AuthResponse, error) {
	user, err := s.repo.GetByEmail(ctx, req.Email)
	if errors.Is(err, domain.ErrNotFound) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, domain.ErrNotFound
	}
	return s.buildAuthResponse(user)
}

func (s *AuthService) buildAuthResponse(user *domain.User) (*domain.AuthResponse, error) {
	access, err := s.generateToken(user, s.jwtSecret, 15*time.Minute)
	if err != nil {
		return nil, err
	}
	refresh, err := s.generateToken(user, s.jwtRefreshSecret, 7*24*time.Hour)
	if err != nil {
		return nil, err
	}
	return &domain.AuthResponse{
		AccessToken:  access,
		RefreshToken: refresh,
		User:         *user,
	}, nil
}

func (s *AuthService) generateToken(user *domain.User, secret string, duration time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"role":    user.Role,
		"exp":     time.Now().Add(duration).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}
