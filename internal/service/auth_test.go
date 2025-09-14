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

type MockClientAuth struct {
	mock.Mock
}

func (m *MockClientAuth) RegisterUser(ctx context.Context, params auth.RegisterRequest) (auth.RegResult, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(auth.RegResult), args.Error(1)
}

func (m *MockClientAuth) LoginUser(ctx context.Context, params auth.LoginRequest) (auth.LoginResult, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(auth.LoginResult), args.Error(1)
}

func TestNewAuth(t *testing.T) {
	mockProtocol := &MockClientAuth{}
	authService := NewAuth(mockProtocol)

	assert.NotNil(t, authService)
	assert.Equal(t, mockProtocol, authService.protocol)
}

func TestAuth_Register_Success(t *testing.T) {
	ctx := context.Background()
	mockProtocol := &MockClientAuth{}

	params := auth.RegisterRequest{Login: "test@example.com", Password: "password"}
	expectedResult := auth.RegResult{}

	mockProtocol.On("RegisterUser", ctx, params).Return(expectedResult, nil)

	authService := NewAuth(mockProtocol)
	result, err := authService.Register(ctx, params)

	require.NoError(t, err)
	assert.Equal(t, expectedResult, result)
	mockProtocol.AssertExpectations(t)
}

func TestAuth_Register_Error(t *testing.T) {
	ctx := context.Background()
	mockProtocol := &MockClientAuth{}

	params := auth.RegisterRequest{Login: "test@example.com", Password: "password"}
	expectedError := errors.New("protocol error")

	mockProtocol.On("RegisterUser", ctx, params).Return(auth.RegResult{}, expectedError)

	authService := NewAuth(mockProtocol)
	_, err := authService.Register(ctx, params)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to register user")
	mockProtocol.AssertExpectations(t)
}

func TestAuth_Login_Success(t *testing.T) {
	ctx := context.Background()
	mockProtocol := &MockClientAuth{}

	params := auth.LoginRequest{Login: "test@example.com", Password: "password"}
	expectedResult := auth.LoginResult{AccessToken: "token"}

	mockProtocol.On("LoginUser", ctx, params).Return(expectedResult, nil)

	authService := NewAuth(mockProtocol)
	result, err := authService.Login(ctx, params)

	require.NoError(t, err)
	assert.Equal(t, expectedResult, result)
	mockProtocol.AssertExpectations(t)
}

func TestAuth_Login_Error(t *testing.T) {
	ctx := context.Background()
	mockProtocol := &MockClientAuth{}

	params := auth.LoginRequest{Login: "test@example.com", Password: "password"}
	expectedError := errors.New("protocol error")

	mockProtocol.On("LoginUser", ctx, params).Return(auth.LoginResult{}, expectedError)

	authService := NewAuth(mockProtocol)
	_, err := authService.Login(ctx, params)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to login user")
	mockProtocol.AssertExpectations(t)
}
