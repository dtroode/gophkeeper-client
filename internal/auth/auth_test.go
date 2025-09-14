package auth

import (
	"context"
	"errors"
	"testing"

	authmodel "github.com/dtroode/gophkeeper-auth/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) Register(ctx context.Context, params authmodel.RegisterRequest) (authmodel.RegResult, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(authmodel.RegResult), args.Error(1)
}

func (m *MockAuthService) Login(ctx context.Context, params authmodel.LoginRequest) (authmodel.LoginResult, error) {
	args := m.Called(ctx, params)
	return args.Get(0).(authmodel.LoginResult), args.Error(1)
}

type MockSessionStore struct {
	mock.Mock
}

func (m *MockSessionStore) GetAccessToken() string {
	args := m.Called()
	return args.String(0)
}

func (m *MockSessionStore) GetRefreshToken() string {
	args := m.Called()
	return args.String(0)
}

func (m *MockSessionStore) GetMasterKey() []byte {
	args := m.Called()
	return args.Get(0).([]byte)
}

func (m *MockSessionStore) SetTokens(accessToken, refreshToken string) {
	m.Called(accessToken, refreshToken)
}

func (m *MockSessionStore) SetMasterKey(key []byte) {
	m.Called(key)
}

type MockEncrypter struct {
	mock.Mock
}

func (m *MockEncrypter) SetMasterKey(key []byte) {
	m.Called(key)
}

func TestNewAuthAdapter(t *testing.T) {
	mockAuth := &MockAuthService{}
	mockSession := &MockSessionStore{}
	mockEncr := &MockEncrypter{}

	adapter := NewAuthAdapter(mockAuth, mockSession, mockEncr)

	assert.NotNil(t, adapter)
	assert.Equal(t, mockAuth, adapter.base)
	assert.Equal(t, mockSession, adapter.session)
	assert.Equal(t, mockEncr, adapter.encr)
}

func TestAuthAdapter_Register(t *testing.T) {
	ctx := context.Background()
	mockAuth := &MockAuthService{}
	mockSession := &MockSessionStore{}
	mockEncr := &MockEncrypter{}

	params := authmodel.RegisterRequest{Login: "test@example.com", Password: "password"}
	expectedResult := authmodel.RegResult{}

	mockAuth.On("Register", ctx, params).Return(expectedResult, nil)

	adapter := NewAuthAdapter(mockAuth, mockSession, mockEncr)
	result, err := adapter.Register(ctx, params)

	require.NoError(t, err)
	assert.Equal(t, expectedResult, result)
	mockAuth.AssertExpectations(t)
}

func TestAuthAdapter_Register_Error(t *testing.T) {
	ctx := context.Background()
	mockAuth := &MockAuthService{}
	mockSession := &MockSessionStore{}
	mockEncr := &MockEncrypter{}

	params := authmodel.RegisterRequest{Login: "test@example.com", Password: "password"}
	expectedError := errors.New("registration failed")

	mockAuth.On("Register", ctx, params).Return(authmodel.RegResult{}, expectedError)

	adapter := NewAuthAdapter(mockAuth, mockSession, mockEncr)
	_, err := adapter.Register(ctx, params)

	require.Error(t, err)
	assert.Equal(t, expectedError, err)
	mockAuth.AssertExpectations(t)
}

func TestAuthAdapter_Login_Success(t *testing.T) {
	ctx := context.Background()
	mockAuth := &MockAuthService{}
	mockSession := &MockSessionStore{}
	mockEncr := &MockEncrypter{}

	params := authmodel.LoginRequest{Login: "test@example.com", Password: "password"}
	loginResult := authmodel.LoginResult{
		AccessToken:  "access-token",
		RefreshToken: "refresh-token",
		MasterKey:    []byte("master-key"),
	}

	mockAuth.On("Login", ctx, params).Return(loginResult, nil)
	mockSession.On("SetTokens", "access-token", "refresh-token").Return()
	mockSession.On("SetMasterKey", []byte("master-key")).Return()
	mockEncr.On("SetMasterKey", []byte("master-key")).Return()

	adapter := NewAuthAdapter(mockAuth, mockSession, mockEncr)
	result, err := adapter.Login(ctx, params)

	require.NoError(t, err)
	assert.Equal(t, loginResult, result)
	mockAuth.AssertExpectations(t)
	mockSession.AssertExpectations(t)
	mockEncr.AssertExpectations(t)
}

func TestAuthAdapter_Login_AuthError(t *testing.T) {
	ctx := context.Background()
	mockAuth := &MockAuthService{}
	mockSession := &MockSessionStore{}
	mockEncr := &MockEncrypter{}

	params := authmodel.LoginRequest{Login: "test@example.com", Password: "password"}
	expectedError := errors.New("login failed")

	mockAuth.On("Login", ctx, params).Return(authmodel.LoginResult{}, expectedError)

	adapter := NewAuthAdapter(mockAuth, mockSession, mockEncr)
	_, err := adapter.Login(ctx, params)

	require.Error(t, err)
	assert.Equal(t, expectedError, err)
	mockAuth.AssertExpectations(t)
}
