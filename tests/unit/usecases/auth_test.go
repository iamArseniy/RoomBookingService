package usecasespackage

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"room-booking/internal/domain"
	"room-booking/internal/infrastructure"
	"room-booking/internal/mocks"
	"room-booking/internal/usecase"
)

func newAuthUsecase(userRepo *mocks.UserRepository) usecase.AuthUsecase {
	return usecase.NewAuthUsecase(userRepo, "test-secret", 24*time.Hour)
}

func TestRegister_Success(t *testing.T) {
	userRepo := mocks.NewUserRepository(t)
	userRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

	uc := newAuthUsecase(userRepo)
	user, err := uc.Register(context.Background(), "test@test.com", "password123", domain.UserRoleUser)

	assert.NoError(t, err)
	assert.Equal(t, "test@test.com", user.Email)
	assert.Equal(t, domain.UserRoleUser, user.Role)
	assert.NotNil(t, user.PasswordHash)
}

func TestRegister_AlreadyExists(t *testing.T) {
	userRepo := mocks.NewUserRepository(t)
	userRepo.On("Create", mock.Anything, mock.Anything).Return(infrastructure.ErrAlreadyExists)

	uc := newAuthUsecase(userRepo)
	_, err := uc.Register(context.Background(), "test@test.com", "password123", domain.UserRoleUser)

	assert.ErrorIs(t, err, infrastructure.ErrAlreadyExists)
}

func TestLogin_Success(t *testing.T) {
	userRepo := mocks.NewUserRepository(t)

	hash := "$2a$10$KQSW6fo9P6LMzDAFOCZGmOyCMj1YlHDENFQeW7SR4FTgR/.0DT1OC" // secret123
	user := &domain.User{
		ID:           "user-1",
		Email:        "test@test.com",
		PasswordHash: &hash,
		Role:         domain.UserRoleUser,
	}
	userRepo.On("GetByEmail", mock.Anything, "test@test.com").Return(user, nil)

	uc := newAuthUsecase(userRepo)
	token, err := uc.Login(context.Background(), "test@test.com", "secret123")

	assert.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestLogin_WrongPassword(t *testing.T) {
	userRepo := mocks.NewUserRepository(t)

	hash := "$2a$10$KQSW6fo9P6LMzDAFOCZGmOyCMj1YlHDENFQeW7SR4FTgR/.0DT1OC"
	user := &domain.User{
		ID:           "user-1",
		Email:        "test@test.com",
		PasswordHash: &hash,
		Role:         domain.UserRoleUser,
	}
	userRepo.On("GetByEmail", mock.Anything, "test@test.com").Return(user, nil)

	uc := newAuthUsecase(userRepo)
	_, err := uc.Login(context.Background(), "test@test.com", "wrongpassword")

	assert.ErrorIs(t, err, usecase.ErrUnauthorized)
}

func TestLogin_UserNotFound(t *testing.T) {
	userRepo := mocks.NewUserRepository(t)
	userRepo.On("GetByEmail", mock.Anything, "notfound@test.com").Return(nil, infrastructure.ErrNotFound)

	uc := newAuthUsecase(userRepo)
	_, err := uc.Login(context.Background(), "notfound@test.com", "password")

	assert.ErrorIs(t, err, usecase.ErrUnauthorized)
}

func TestValidateToken_Success(t *testing.T) {
	userRepo := mocks.NewUserRepository(t)
	uc := newAuthUsecase(userRepo)

	userRepo.On("GetByID", mock.Anything, mock.Anything).Return(nil, infrastructure.ErrNotFound)
	userRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

	token, err := uc.DummyLogin(context.Background(), domain.UserRoleUser)
	assert.NoError(t, err)

	claims, err := uc.ValidateToken(token)
	assert.NoError(t, err)
	assert.Equal(t, domain.UserRoleUser, claims.Role)
}

func TestValidateToken_Invalid(t *testing.T) {
	userRepo := mocks.NewUserRepository(t)
	uc := newAuthUsecase(userRepo)

	_, err := uc.ValidateToken("invalid.token.here")
	assert.ErrorIs(t, err, usecase.ErrUnauthorized)
}

func TestDummyLogin_InvalidRole(t *testing.T) {
	userRepo := mocks.NewUserRepository(t)
	uc := newAuthUsecase(userRepo)

	_, err := uc.DummyLogin(context.Background(), "superadmin")
	assert.ErrorIs(t, err, usecase.ErrForbidden)
}

func TestDummyLogin_AdminRole(t *testing.T) {
	userRepo := mocks.NewUserRepository(t)
	userRepo.On("GetByID", mock.Anything, mock.Anything).Return(nil, infrastructure.ErrNotFound)
	userRepo.On("Create", mock.Anything, mock.Anything).Return(nil)

	uc := newAuthUsecase(userRepo)
	token, err := uc.DummyLogin(context.Background(), domain.UserRoleAdmin)

	assert.NoError(t, err)
	assert.NotEmpty(t, token)
}
