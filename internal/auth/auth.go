package auth

import (
	"context"

	authmodel "github.com/dtroode/gophkeeper-auth/model"
	"github.com/dtroode/gophkeeper-client/internal/model"
)

// Encrypter defines the interface for setting a master key used for encryption.
type Encrypter interface {
	SetMasterKey([]byte)
}

// AuthAdapter adapts AuthService results to also update session and encrypter.
type AuthAdapter struct {
	base    model.AuthService
	session model.SessionStore
	encr    Encrypter
}

// NewAuthAdapter creates a new AuthAdapter.
func NewAuthAdapter(base model.AuthService, session model.SessionStore, encr Encrypter) *AuthAdapter {
	return &AuthAdapter{base: base, session: session, encr: encr}
}

// Register registers a new user through the underlying AuthService.
func (a *AuthAdapter) Register(ctx context.Context, params authmodel.RegisterRequest) (authmodel.RegResult, error) {
	return a.base.Register(ctx, params)
}

// Login authenticates a user and stores tokens and master key in session and encrypter.
func (a *AuthAdapter) Login(ctx context.Context, params authmodel.LoginRequest) (authmodel.LoginResult, error) {
	res, err := a.base.Login(ctx, params)
	if err != nil {
		return res, err
	}
	a.session.SetTokens(res.AccessToken, res.RefreshToken)
	a.session.SetMasterKey(res.MasterKey)
	a.encr.SetMasterKey(res.MasterKey)
	return res, nil
}
