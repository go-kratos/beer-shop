package biz

import (
	"context"
	"errors"
	"net/mail"
	"strings"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"golang.org/x/crypto/bcrypt"
)

type AuthUsecase struct {
	users   UserRepo
	limiter LoginLimiter
}

func NewAuthUsecase(users UserRepo, limiter LoginLimiter) *AuthUsecase {
	return &AuthUsecase{users: users, limiter: limiter}
}

func NormalizeEmail(value string) string { return strings.ToLower(strings.TrimSpace(value)) }

func validateEmail(value string) error {
	address, err := mail.ParseAddress(value)
	if err != nil || !strings.EqualFold(address.Address, value) || len(value) > 254 {
		return InvalidInput("a valid email is required")
	}
	return nil
}

func validatePassword(password string) error {
	if len([]byte(password)) < 8 || len([]byte(password)) > 72 {
		return InvalidInput("password must be 8-72 bytes")
	}
	return nil
}

func (uc *AuthUsecase) Register(ctx context.Context, email, password, name string) (*User, error) {
	email = NormalizeEmail(email)
	name = strings.TrimSpace(name)
	if err := validateEmail(email); err != nil {
		return nil, err
	}
	if err := validatePassword(password); err != nil {
		return nil, err
	}
	if name == "" || len([]rune(name)) > 80 {
		return nil, InvalidInput("name must contain 1-80 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	user := &User{Email: email, Name: name, Role: RoleCustomer, Active: true, PasswordHash: string(hash)}
	if err := uc.users.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (uc *AuthUsecase) Login(ctx context.Context, email, password string) (*User, error) {
	email = NormalizeEmail(email)
	if uc.limiter != nil {
		allowed, err := uc.limiter.Allow(ctx, email)
		if err == nil && !allowed {
			return nil, ErrTooManyAttempts
		}
	}
	if err := validateEmail(email); err != nil {
		return nil, ErrInvalidCredentials
	}
	if len([]byte(password)) == 0 || len([]byte(password)) > 72 {
		return nil, ErrInvalidCredentials
	}
	user, err := uc.users.GetByEmail(ctx, email)
	if err != nil {
		if kerrors.Is(err, ErrUserNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
		return nil, ErrInvalidCredentials
	}
	if !user.Active {
		return nil, ErrInactiveUser
	}
	return user, nil
}

func (uc *AuthUsecase) Me(ctx context.Context, userID int64) (*User, error) {
	user, err := uc.users.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if !user.Active {
		return nil, ErrInactiveUser
	}
	return user, nil
}

func IsNotFound(err error) bool {
	return errors.Is(err, ErrUserNotFound) || errors.Is(err, ErrProductNotFound) ||
		errors.Is(err, ErrAddressNotFound) || errors.Is(err, ErrOrderNotFound)
}
