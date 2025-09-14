package handlers

import (
	"context"
	"errors"
	"fmt"

	authModel "github.com/dtroode/gophkeeper-auth/model"
	"github.com/dtroode/gophkeeper-client/internal/logger"
	"github.com/dtroode/gophkeeper-client/internal/model"
)

// AuthHandler handles authentication-related CLI commands.
type AuthHandler struct {
	authService model.AuthService
	logger      *logger.Logger
}

// NewAuth creates a new AuthHandler.
func NewAuth(authService model.AuthService, logger *logger.Logger) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		logger:      logger,
	}
}

// Register executes user registration flow in CLI.
func (h *AuthHandler) Register(ctx context.Context) error {
	fmt.Print("Enter username: ")
	username, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read username failed", "err", err)
		}
		return fmt.Errorf("failed to read username: %w", err)
	}

	fmt.Print("Enter password: ")
	password, err := ReadPassword()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read password failed", "err", err)
		}
		return fmt.Errorf("failed to read password: %w", err)
	}

	if h.authService == nil {
		if h.logger != nil {
			h.logger.Error("auth service not initialized")
		}
		return fmt.Errorf("auth service not initialized (P0)")
	}

	params := authModel.RegisterRequest{
		Login:    username,
		Password: password,
	}

	result, err := h.authService.Register(ctx, params)
	if err != nil {
		if !errors.Is(err, model.ErrUserAlreadyExists) {
			if h.logger != nil {
				h.logger.Error("register failed", "err", err)
			}
		}
		return err
	}

	output := map[string]interface{}{
		"status":  "success",
		"message": "User registered successfully",
		"result":  result,
	}

	return PrintJSON(output)
}

// Login executes user login flow in CLI.
func (h *AuthHandler) Login(ctx context.Context) error {
	fmt.Print("Enter username: ")
	username, err := ReadLine()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read username failed", "err", err)
		}
		return fmt.Errorf("failed to read username: %w", err)
	}

	fmt.Print("Enter password: ")
	password, err := ReadPassword()
	if err != nil {
		if h.logger != nil {
			h.logger.Error("read password failed", "err", err)
		}
		return fmt.Errorf("failed to read password: %w", err)
	}

	if h.authService == nil {
		if h.logger != nil {
			h.logger.Error("auth service not initialized")
		}
		return fmt.Errorf("auth service not initialized (P0)")
	}

	params := authModel.LoginRequest{
		Login:    username,
		Password: password,
	}

	result, err := h.authService.Login(ctx, params)
	if err != nil {
		return err
	}

	output := map[string]interface{}{
		"status":  "success",
		"message": "Login successful",
		"result":  result,
	}

	return PrintJSON(output)
}
