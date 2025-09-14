package model

import (
	"context"

	authModel "github.com/dtroode/gophkeeper-auth/model"
)

type AuthService interface {
	Register(ctx context.Context, params authModel.RegisterRequest) (authModel.RegResult, error)
	Login(ctx context.Context, params authModel.LoginRequest) (authModel.LoginResult, error)
}

type RegisterUserParams struct {
	FirstName string
	LastName  string
	Email     string
	Password  string
}

type LoginUserParams struct {
	Email    string
	Password string
}
