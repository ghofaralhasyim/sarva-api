package service

import (
	"errors"
	"sarvaapi/config"
	"sarvaapi/middleware"
	"sarvaapi/model"
	"sarvaapi/repository"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService struct {
	adminRepo *repository.AdminRepository
	config    *config.Config
}

func NewAuthService(adminRepo *repository.AdminRepository, config *config.Config) *AuthService {
	return &AuthService{
		adminRepo: adminRepo,
		config:    config,
	}
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token     string    `json:"token"`
	Admin     AdminInfo `json:"admin"`
	ExpiresAt time.Time `json:"expires_at"`
}

type AdminInfo struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
}

type CreateAdminRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
	FullName string `json:"full_name" binding:"required"`
}

func (s *AuthService) Login(req LoginRequest) (*LoginResponse, error) {
	// Get admin by username
	admin, err := s.adminRepo.GetByUsername(req.Username)
	if err != nil {
		return nil, errors.New("invalid username or password")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid username or password")
	}

	// Generate JWT token
	expiresAt := time.Now().Add(24 * time.Hour) // Token valid for 24 hours

	claims := &middleware.Claims{
		AdminID:  admin.ID,
		Username: admin.Username,
		Email:    admin.Email,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.config.JWTSecret))
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &LoginResponse{
		Token: tokenString,
		Admin: AdminInfo{
			ID:       admin.ID,
			Username: admin.Username,
			Email:    admin.Email,
			FullName: admin.FullName,
		},
		ExpiresAt: expiresAt,
	}, nil
}

func (s *AuthService) CreateAdmin(req CreateAdminRequest) (*AdminInfo, error) {
	// Check if username already exists
	if _, err := s.adminRepo.GetByUsername(req.Username); err == nil {
		return nil, errors.New("username already exists")
	}

	// Check if email already exists
	if _, err := s.adminRepo.GetByEmail(req.Email); err == nil {
		return nil, errors.New("email already exists")
	}

	// Hash password
	hashedPassword, err := HashPassword(req.Password)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Create admin
	admin := &model.Admin{
		Username: req.Username,
		Email:    req.Email,
		Password: hashedPassword,
		FullName: req.FullName,
		IsActive: true,
	}

	if err := s.adminRepo.Create(admin); err != nil {
		return nil, errors.New("failed to create admin")
	}

	return &AdminInfo{
		ID:       admin.ID,
		Username: admin.Username,
		Email:    admin.Email,
		FullName: admin.FullName,
	}, nil
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}
