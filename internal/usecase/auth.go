package usecase

import (
	"context"
	"errors"
	"fmt"
	"room-booking/internal/domain"
	"room-booking/internal/infrastructure"
	"room-booking/internal/repository"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

const (
	dummyAdminID = "00000000-0000-0000-0000-000000000001"
	dummyUserId  = "00000000-0000-0000-0000-000000000002"
)

type AuthUsecase interface {
	DummyLogin(ctx context.Context, role domain.UserRole) (string, error)
	ValidateToken(token string) (*domain.Claims, error)
	Login(ctx context.Context, email, password string) (string, error)
	Register(ctx context.Context, email, password string, role domain.UserRole) (*domain.User, error)
}

type authUsecase struct {
	userRepo  repository.UserRepository
	jwtSecret string
	jwtTTL    time.Duration
}

func NewAuthUsecase(
	userRepo repository.UserRepository,
	jwtSecret string,
	jwtTTL time.Duration,
) AuthUsecase {
	return &authUsecase{
		userRepo:  userRepo,
		jwtSecret: jwtSecret,
		jwtTTL:    jwtTTL,
	}
}

func (uc *authUsecase) DummyLogin(ctx context.Context, role domain.UserRole) (string, error) {
	if role != domain.UserRoleUser && role != domain.UserRoleAdmin {
		return "", ErrForbidden
	}
	userID := dummyUserId
	if role == domain.UserRoleAdmin {
		userID = dummyAdminID
	}
	if err := uc.ensureUserExists(ctx, userID, role); err != nil {
		return "", fmt.Errorf("authUsecase.DummyLogin ensure user: %w", err)
	}
	token, err := uc.generateToken(userID, role)
	if err != nil {
		return "", fmt.Errorf("authUsecase.DummyLogin generate token: %w", err)
	}
	return token, nil
}

func (uc *authUsecase) generateToken(userID string, role domain.UserRole) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"role":    string(role),
		"exp":     time.Now().Add(uc.jwtTTL).Unix(),
		"iat":     time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(uc.jwtSecret))
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}

	return signed, nil
}

func (uc *authUsecase) ensureUserExists(ctx context.Context, userID string, role domain.UserRole) error {
	_, err := uc.userRepo.GetByID(ctx, userID)
	if errors.Is(err, infrastructure.ErrNotFound) {
		email := "dummy-user@example.com"
		if role == domain.UserRoleUser {
			email = "dummy-admin@example.com"
		}
		user := &domain.User{
			ID:        userID,
			Email:     email,
			Role:      role,
			CreatedAt: time.Now().UTC(),
		}
		if err := uc.userRepo.Create(ctx, user); err != nil {
			if errors.Is(err, infrastructure.ErrAlreadyExists) {
				return nil
			}
			return fmt.Errorf("create dummy user: %w", err)
		}
		return nil
	}
	return err
}

func (uc *authUsecase) Login(ctx context.Context, email, password string) (string, error) {
	user, err := uc.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return "", ErrUnauthorized
	}
	if user.PasswordHash == nil || !checkPassword(*user.PasswordHash, password) {
		return "", ErrUnauthorized
	}
	return uc.generateToken(user.ID, user.Role)
}

func (uc *authUsecase) Register(ctx context.Context, email, password string, role domain.UserRole) (*domain.User, error) {
	hash, err := hashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	user := &domain.User{
		ID:           uuid.New().String(),
		Email:        email,
		PasswordHash: &hash,
		Role:         role,
		CreatedAt:    time.Now().UTC(),
	}
	if err := uc.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (uc *authUsecase) ValidateToken(tokenStr string) (*domain.Claims, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(uc.jwtSecret), nil
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrUnauthorized, err.Error())
	}

	mapClaims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, ErrUnauthorized
	}

	userID, ok := mapClaims["user_id"].(string)
	if !ok {
		return nil, ErrUnauthorized
	}

	roleStr, ok := mapClaims["role"].(string)
	if !ok {
		return nil, ErrUnauthorized
	}

	return &domain.Claims{
		UserID: userID,
		Role:   domain.UserRole(roleStr),
	}, nil
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func checkPassword(hash, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
