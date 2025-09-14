package handlers

import (
	"context"
	"testing"

	authModel "github.com/dtroode/gophkeeper-auth/model"
	"github.com/dtroode/gophkeeper-client/internal/logger"
	"github.com/dtroode/gophkeeper-client/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) Register(ctx context.Context, params authModel.RegisterRequest) (authModel.RegResult, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(authModel.RegResult), args.Error(1)
}

func (m *MockAuthService) Login(ctx context.Context, params authModel.LoginRequest) (authModel.LoginResult, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(authModel.LoginResult), args.Error(1)
}

func TestNewAuth(t *testing.T) {
	mockService := &MockAuthService{}
	logger := logger.New(0)

	handler := NewAuth(mockService, logger)

	assert.NotNil(t, handler)
	assert.Equal(t, mockService, handler.authService)
	assert.Equal(t, logger, handler.logger)
}

func TestAuthHandler_WithNilService(t *testing.T) {
	logger := logger.New(0)
	handler := NewAuth(nil, logger)

	assert.NotNil(t, handler)
	assert.Nil(t, handler.authService)
	assert.Equal(t, logger, handler.logger)
}

func TestAuthHandler_WithNilLogger(t *testing.T) {
	mockService := &MockAuthService{}
	handler := NewAuth(mockService, nil)

	assert.NotNil(t, handler)
	assert.Equal(t, mockService, handler.authService)
	assert.Nil(t, handler.logger)
}

// Тесты для структурной целостности без реального I/O
func TestAuthHandler_Structure(t *testing.T) {
	tests := []struct {
		name        string
		authService model.AuthService
		logger      *logger.Logger
		expectNil   bool
	}{
		{
			name:        "with service and logger",
			authService: &MockAuthService{},
			logger:      logger.New(0),
			expectNil:   false,
		},
		{
			name:        "with nil service",
			authService: nil,
			logger:      logger.New(0),
			expectNil:   false,
		},
		{
			name:        "with nil logger",
			authService: &MockAuthService{},
			logger:      nil,
			expectNil:   false,
		},
		{
			name:        "with both nil",
			authService: nil,
			logger:      nil,
			expectNil:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewAuth(tt.authService, tt.logger)

			if tt.expectNil {
				assert.Nil(t, handler)
			} else {
				assert.NotNil(t, handler)
				assert.Equal(t, tt.authService, handler.authService)
				assert.Equal(t, tt.logger, handler.logger)
			}
		})
	}
}

// Тест для проверки инициализации полей
func TestAuthHandler_Fields(t *testing.T) {
	mockService := &MockAuthService{}
	logger := logger.New(0)

	handler := &AuthHandler{
		authService: mockService,
		logger:      logger,
	}

	assert.Equal(t, mockService, handler.authService)
	assert.Equal(t, logger, handler.logger)
}
