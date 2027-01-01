package services

import (
	"context"
	"errors"
	"os"
	"time"

	postgres "neurufluventlocalcloud/server/internal/users/data"
	udtos "neurufluventlocalcloud/server/internal/users/dtos"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	RegisterUser(ctx context.Context, request udtos.CreateUserDTO) (string, error)
	LoginUser(ctx context.Context, request udtos.LoginUserDTO) (string, error)
	ParseToken(tokenString string) (string, error)
	GetProfile(ctx context.Context, email string) (*udtos.UserDTOforResponse, error)
}

type authService struct {
	userRepo postgres.UserRepository
}

func NewAuthService(userRepo postgres.UserRepository) AuthService {
	return &authService{userRepo: userRepo}
}

func (s *authService) RegisterUser(ctx context.Context, request udtos.CreateUserDTO) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	newUser := udtos.UserDTO{
		Email:    request.Email,
		Username: request.Username,
		Password: string(hashedPassword),
		Role:     "user",
	}

	_, err = s.userRepo.Create(ctx, newUser)
	if err != nil {
		return "", err
	}

	return CreateToken(request.Email)
}

func (s *authService) GetProfile(ctx context.Context, email string) (*udtos.UserDTOforResponse, error) {
	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, postgres.ErrUserNotFound) {
			return nil, ErrProfileNotFound
		}
		return nil, err
	}

	return &udtos.UserDTOforResponse{
		Email:    user.Email,
		Username: user.Username,
		Role:     user.Role,
	}, nil
}

func CreateToken(subject string) (string, error) {
	signingKey := []byte(getEnv("mySecretKey", "mySecretKey"))

	claims := jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(72 * time.Hour)),
		Issuer:    "go-learn-backend",
		Subject:   subject,
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(signingKey)
}

var ErrInvalidCredentials = errors.New("invalid email or password")
var ErrProfileNotFound = errors.New("profile not found")

func (s *authService) LoginUser(ctx context.Context, request udtos.LoginUserDTO) (string, error) {
	existingUser, err := s.userRepo.GetByEmail(ctx, request.Email)
	if err != nil {
		if errors.Is(err, postgres.ErrUserNotFound) {
			return "", ErrInvalidCredentials
		}
		return "", err
	}

	err = bcrypt.CompareHashAndPassword([]byte(existingUser.PasswordHash), []byte(request.Password))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return "", ErrInvalidCredentials
		}
		return "", err
	}

	return CreateToken(existingUser.Email)
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func (s *authService) ParseToken(tokenString string) (string, error) {
	env := getEnv("mySecretKey", "mySecretKey")
	signingKey := []byte(env)

	token, err := jwt.ParseWithClaims(tokenString, &jwt.RegisteredClaims{}, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return signingKey, nil
	})
	if err != nil {
		return "", err
	}

	if claims, ok := token.Claims.(*jwt.RegisteredClaims); ok && token.Valid {
		if claims.Issuer != "go-learn-backend" {
			return "", errors.New("invalid token issuer")
		}
		return claims.Subject, nil
	}

	return "", errors.New("invalid token")
}
