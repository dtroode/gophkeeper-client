package service

import (
	"context"
	"fmt"

	auth "github.com/dtroode/gophkeeper-auth/model"
)

type Auth struct {
	protocol auth.ClientAuth
}

func NewAuth(
	protocol auth.ClientAuth,
) *Auth {
	return &Auth{
		protocol: protocol,
	}
}

func (a *Auth) Register(ctx context.Context, params auth.RegisterRequest) (auth.RegResult, error) {
	res, err := a.protocol.RegisterUser(ctx, params)

	if err != nil {
		return auth.RegResult{}, fmt.Errorf("failed to register user: %w", err)
	}

	return res, nil
}

func (a *Auth) Login(ctx context.Context, params auth.LoginRequest) (auth.LoginResult, error) {
	res, err := a.protocol.LoginUser(ctx, params)
	if err != nil {
		return auth.LoginResult{}, fmt.Errorf("failed to login user: %w", err)
	}

	return res, nil
}
