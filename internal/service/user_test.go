package service

import (
	"context"
	"errors"
	"testing"

	auth "github.com/dtroode/gophkeeper-auth/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) Register(ctx context.Context, params auth.RegisterRequest) (auth.RegResult, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(auth.RegResult), args.Error(1)
}

func (m *MockAuthService) Login(ctx context.Context, params auth.LoginRequest) (auth.LoginResult, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(auth.LoginResult), args.Error(1)
}

func TestNewUser(t *testing.T) {
	mockAuth := &MockAuthService{}
	user := NewUser(mockAuth)

	assert.NotNil(t, user)
	assert.Equal(t, mockAuth, user.authService)
}

func TestUser_Register_Success(t *testing.T) {
	ctx := context.Background()
	mockAuth := &MockAuthService{}

	params := auth.RegisterRequest{Login: "test@example.com", Password: "password"}
	expectedResult := auth.RegResult{}

	mockAuth.On("Register", ctx, params).Return(expectedResult, nil)

	user := NewUser(mockAuth)
	result, err := user.Register(ctx, params)

	require.NoError(t, err)
	assert.Equal(t, expectedResult, result)
	mockAuth.AssertExpectations(t)
}

func TestUser_Register_Error(t *testing.T) {
	ctx := context.Background()
	mockAuth := &MockAuthService{}

	params := auth.RegisterRequest{Login: "test@example.com", Password: "password"}
	expectedError := errors.New("registration failed")

	mockAuth.On("Register", ctx, params).Return(auth.RegResult{}, expectedError)

	user := NewUser(mockAuth)
	_, err := user.Register(ctx, params)

	require.Error(t, err)
	assert.Equal(t, expectedError, err)
	mockAuth.AssertExpectations(t)
}

func TestUser_Login_Success(t *testing.T) {
	ctx := context.Background()
	mockAuth := &MockAuthService{}

	params := auth.LoginRequest{Login: "test@example.com", Password: "password"}
	expectedResult := auth.LoginResult{AccessToken: "token"}

	mockAuth.On("Login", ctx, params).Return(expectedResult, nil)

	user := NewUser(mockAuth)
	result, err := user.Login(ctx, params)

	require.NoError(t, err)
	assert.Equal(t, expectedResult, result)
	mockAuth.AssertExpectations(t)
}

func TestUser_Login_Error(t *testing.T) {
	ctx := context.Background()
	mockAuth := &MockAuthService{}

	params := auth.LoginRequest{Login: "test@example.com", Password: "password"}
	expectedError := errors.New("login failed")

	mockAuth.On("Login", ctx, params).Return(auth.LoginResult{}, expectedError)

	user := NewUser(mockAuth)
	_, err := user.Login(ctx, params)

	require.Error(t, err)
	assert.Equal(t, expectedError, err)
	mockAuth.AssertExpectations(t)
}
