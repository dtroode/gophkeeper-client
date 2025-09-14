package service

import (
	"context"

	auth "github.com/dtroode/gophkeeper-auth/model"
)

// AuthService defines the minimal auth operations used by User service.
type AuthService interface {
	Register(ctx context.Context, params auth.RegisterRequest) (auth.RegResult, error)
	Login(ctx context.Context, params auth.LoginRequest) (auth.LoginResult, error)
}

// User provides user-level operations backed by AuthService.
type User struct {
	authService AuthService
}

// NewUser creates a new User service.
func NewUser(authService AuthService) *User {
	return &User{
		authService: authService,
	}
}

// Register registers a new user.
func (u *User) Register(ctx context.Context, params auth.RegisterRequest) (auth.RegResult, error) {
	return u.authService.Register(ctx, params)
}

// Login authenticates a user and returns auth result.
func (u *User) Login(ctx context.Context, params auth.LoginRequest) (auth.LoginResult, error) {
	return u.authService.Login(ctx, params)
}
