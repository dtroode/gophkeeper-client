//go:build integration

package server

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockSessionStore для тестирования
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

func (m *MockSessionStore) SetTokens(accessToken, refreshToken string) {
	m.Called(accessToken, refreshToken)
}

func (m *MockSessionStore) GetMasterKey() []byte {
	args := m.Called()
	return args.Get(0).([]byte)
}

func (m *MockSessionStore) SetMasterKey(key []byte) {
	m.Called(key)
}

func TestNewAPIAuthAdapter(t *testing.T) {
	mockClient := &MockAPIClient{}
	api := NewAPI(mockClient)
	mockSession := &MockSessionStore{}

	adapter := NewAPIAuthAdapter(api, mockSession)

	assert.NotNil(t, adapter)
	assert.Equal(t, api, adapter.base)
	assert.Equal(t, mockSession, adapter.session)
}

func TestAPIAuthAdapter_TokenHandling(t *testing.T) {
	tests := []struct {
		name        string
		accessToken string
	}{
		{
			name:        "with token",
			accessToken: "valid-token",
		},
		{
			name:        "empty token",
			accessToken: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockAPIClient{}
			api := NewAPI(mockClient)
			mockSession := &MockSessionStore{}

			adapter := NewAPIAuthAdapter(api, mockSession)

			assert.NotNil(t, adapter)
			assert.Equal(t, api, adapter.base)
			assert.Equal(t, mockSession, adapter.session)
		})
	}
}

func TestAPIAuthAdapter_WithBearerIntegration(t *testing.T) {
	mockClient := &MockAPIClient{}
	api := NewAPI(mockClient)
	mockSession := &MockSessionStore{}

	mockSession.On("GetAccessToken").Return("test-token")

	adapter := NewAPIAuthAdapter(api, mockSession)

	ctx := context.Background()
	ctxWithBearer := WithBearer(ctx, mockSession.GetAccessToken())

	assert.NotEqual(t, ctx, ctxWithBearer)
	assert.NotNil(t, adapter)

	mockSession.AssertExpectations(t)
}

func TestAPIAuthAdapter_Structure(t *testing.T) {
	mockClient := &MockAPIClient{}
	api := NewAPI(mockClient)
	mockSession := &MockSessionStore{}

	adapter := NewAPIAuthAdapter(api, mockSession)

	assert.NotNil(t, adapter.base)
	assert.NotNil(t, adapter.session)
	assert.Equal(t, api, adapter.base)
	assert.Equal(t, mockSession, adapter.session)
}
