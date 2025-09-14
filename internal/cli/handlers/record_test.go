package handlers

import (
	"context"
	"errors"
	"testing"

	"github.com/dtroode/gophkeeper-client/internal/logger"
	"github.com/dtroode/gophkeeper-client/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRecordsService для тестирования
type MockRecordsService struct {
	mock.Mock
}

func (m *MockRecordsService) CreateLogin(ctx context.Context, params model.CreateLoginParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

func (m *MockRecordsService) CreateBinary(ctx context.Context, params model.CreateBinaryParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

func (m *MockRecordsService) CreateNote(ctx context.Context, params model.CreateNoteParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

func (m *MockRecordsService) CreateCard(ctx context.Context, params model.CreateCardParams) error {
	args := m.Called(ctx, params)
	return args.Error(0)
}

func (m *MockRecordsService) GetLogin(ctx context.Context, id string) (model.LoginRecord, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(model.LoginRecord), args.Error(1)
}

func (m *MockRecordsService) GetBinary(ctx context.Context, id string) (model.BinaryRecord, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(model.BinaryRecord), args.Error(1)
}

func (m *MockRecordsService) GetNote(ctx context.Context, id string) (model.NoteRecord, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(model.NoteRecord), args.Error(1)
}

func (m *MockRecordsService) GetCard(ctx context.Context, id string) (model.CardRecord, error) {
	args := m.Called(ctx, id)
	return args.Get(0).(model.CardRecord), args.Error(1)
}

func (m *MockRecordsService) ListLogins(ctx context.Context) ([]model.RecordMetadata, error) {
	args := m.Called(ctx)
	return args.Get(0).([]model.RecordMetadata), args.Error(1)
}

func (m *MockRecordsService) ListBinaries(ctx context.Context) ([]model.RecordMetadata, error) {
	args := m.Called(ctx)
	return args.Get(0).([]model.RecordMetadata), args.Error(1)
}

func (m *MockRecordsService) ListNotes(ctx context.Context) ([]model.RecordMetadata, error) {
	args := m.Called(ctx)
	return args.Get(0).([]model.RecordMetadata), args.Error(1)
}

func (m *MockRecordsService) ListCards(ctx context.Context) ([]model.RecordMetadata, error) {
	args := m.Called(ctx)
	return args.Get(0).([]model.RecordMetadata), args.Error(1)
}

func (m *MockRecordsService) UpdateLogin(ctx context.Context, id string, params model.CreateLoginParams) error {
	args := m.Called(ctx, id, params)
	return args.Error(0)
}

func (m *MockRecordsService) UpdateBinary(ctx context.Context, id string, params model.CreateBinaryParams) error {
	args := m.Called(ctx, id, params)
	return args.Error(0)
}

func (m *MockRecordsService) UpdateNote(ctx context.Context, id string, params model.CreateNoteParams) error {
	args := m.Called(ctx, id, params)
	return args.Error(0)
}

func (m *MockRecordsService) UpdateCard(ctx context.Context, id string, params model.CreateCardParams) error {
	args := m.Called(ctx, id, params)
	return args.Error(0)
}

func (m *MockRecordsService) DeleteLogin(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRecordsService) DeleteBinary(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRecordsService) DeleteNote(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockRecordsService) DeleteCard(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestNewRecord(t *testing.T) {
	mockService := &MockRecordsService{}
	mockLogger := &logger.Logger{}

	handler := NewRecord(mockService, mockLogger)

	assert.NotNil(t, handler)
	assert.Equal(t, mockService, handler.recordService)
	assert.Equal(t, mockLogger, handler.logger)
}

func TestRecordHandler_NewRecordWithNilLogger(t *testing.T) {
	mockService := &MockRecordsService{}

	handler := NewRecord(mockService, nil)

	assert.NotNil(t, handler)
	assert.Equal(t, mockService, handler.recordService)
	assert.Nil(t, handler.logger)
}

func TestRecordHandler_ListLogins(t *testing.T) {
	tests := []struct {
		name          string
		mockRecords   []model.RecordMetadata
		mockError     error
		expectedError bool
	}{
		{
			name: "successful list",
			mockRecords: []model.RecordMetadata{
				{
					ID:   "id1",
					Name: "login1",
					Type: model.RecordTypeLogin,
				},
				{
					ID:   "id2",
					Name: "login2",
					Type: model.RecordTypeLogin,
				},
			},
		},
		{
			name:          "service error",
			mockError:     errors.New("service error"),
			expectedError: true,
		},
		{
			name:        "empty list",
			mockRecords: []model.RecordMetadata{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &MockRecordsService{}
			var mockLogger *logger.Logger

			mockService.On("ListLogins", mock.Anything).Return(tt.mockRecords, tt.mockError)

			handler := NewRecord(mockService, mockLogger)
			err := handler.ListLogins(context.Background())

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestRecordHandler_ListBinaries(t *testing.T) {
	tests := []struct {
		name          string
		mockRecords   []model.RecordMetadata
		mockError     error
		expectedError bool
	}{
		{
			name: "successful list",
			mockRecords: []model.RecordMetadata{
				{
					ID:   "id1",
					Name: "binary1",
					Type: model.RecordTypeBinary,
				},
			},
		},
		{
			name:          "service error",
			mockError:     errors.New("service error"),
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &MockRecordsService{}
			var mockLogger *logger.Logger

			mockService.On("ListBinaries", mock.Anything).Return(tt.mockRecords, tt.mockError)

			handler := NewRecord(mockService, mockLogger)
			err := handler.ListBinaries(context.Background())

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestRecordHandler_ListNotes(t *testing.T) {
	tests := []struct {
		name          string
		mockRecords   []model.RecordMetadata
		mockError     error
		expectedError bool
	}{
		{
			name: "successful list",
			mockRecords: []model.RecordMetadata{
				{
					ID:   "id1",
					Name: "note1",
					Type: model.RecordTypeNote,
				},
			},
		},
		{
			name:          "service error",
			mockError:     errors.New("service error"),
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &MockRecordsService{}
			var mockLogger *logger.Logger

			mockService.On("ListNotes", mock.Anything).Return(tt.mockRecords, tt.mockError)

			handler := NewRecord(mockService, mockLogger)
			err := handler.ListNotes(context.Background())

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestRecordHandler_ListCards(t *testing.T) {
	tests := []struct {
		name          string
		mockRecords   []model.RecordMetadata
		mockError     error
		expectedError bool
	}{
		{
			name: "successful list",
			mockRecords: []model.RecordMetadata{
				{
					ID:   "id1",
					Name: "card1",
					Type: model.RecordTypeCard,
				},
			},
		},
		{
			name:          "service error",
			mockError:     errors.New("service error"),
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &MockRecordsService{}
			var mockLogger *logger.Logger

			mockService.On("ListCards", mock.Anything).Return(tt.mockRecords, tt.mockError)

			handler := NewRecord(mockService, mockLogger)
			err := handler.ListCards(context.Background())

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestRecordHandler_GetLogin(t *testing.T) {
	tests := []struct {
		name          string
		id            string
		mockRecord    model.LoginRecord
		mockError     error
		expectedError bool
	}{
		{
			name: "successful get",
			id:   "test-id",
			mockRecord: model.LoginRecord{
				Metadata: model.RecordMetadata{
					ID:   "test-id",
					Name: "test-login",
					Type: model.RecordTypeLogin,
				},
				Payload: struct {
					Login    string
					Password string
					Links    []string
				}{
					Login:    "testuser",
					Password: "testpass",
					Links:    []string{"https://example.com"},
				},
			},
		},
		{
			name:          "service error",
			id:            "test-id",
			mockError:     errors.New("service error"),
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &MockRecordsService{}
			var mockLogger *logger.Logger

			mockService.On("GetLogin", mock.Anything, tt.id).Return(tt.mockRecord, tt.mockError)

			handler := NewRecord(mockService, mockLogger)
			err := handler.GetLogin(context.Background(), tt.id)

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestRecordHandler_GetBinary(t *testing.T) {
	tests := []struct {
		name          string
		id            string
		mockRecord    model.BinaryRecord
		mockError     error
		expectedError bool
	}{
		{
			name:          "service error",
			id:            "test-id",
			mockError:     errors.New("service error"),
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &MockRecordsService{}
			var mockLogger *logger.Logger

			mockService.On("GetBinary", mock.Anything, tt.id).Return(tt.mockRecord, tt.mockError)

			handler := NewRecord(mockService, mockLogger)
			err := handler.GetBinary(context.Background(), tt.id)

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestRecordHandler_GetNote(t *testing.T) {
	tests := []struct {
		name          string
		id            string
		mockRecord    model.NoteRecord
		mockError     error
		expectedError bool
	}{
		{
			name: "successful get",
			id:   "test-id",
			mockRecord: model.NoteRecord{
				Metadata: model.RecordMetadata{
					ID:   "test-id",
					Name: "test-note",
					Type: model.RecordTypeNote,
				},
				Payload: struct {
					Text string
				}{
					Text: "test content",
				},
			},
		},
		{
			name:          "service error",
			id:            "test-id",
			mockError:     errors.New("service error"),
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &MockRecordsService{}
			var mockLogger *logger.Logger

			mockService.On("GetNote", mock.Anything, tt.id).Return(tt.mockRecord, tt.mockError)

			handler := NewRecord(mockService, mockLogger)
			err := handler.GetNote(context.Background(), tt.id)

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestRecordHandler_GetCard(t *testing.T) {
	tests := []struct {
		name          string
		id            string
		mockRecord    model.CardRecord
		mockError     error
		expectedError bool
	}{
		{
			name: "successful get",
			id:   "test-id",
			mockRecord: model.CardRecord{
				Metadata: model.RecordMetadata{
					ID:   "test-id",
					Name: "test-card",
					Type: model.RecordTypeCard,
				},
				Payload: struct {
					CardholderName  string
					Number          string
					Brand           string
					ExpirationMonth int
					ExpirationYear  int
					SecurityCode    string
				}{
					Number:       "1234567890123456",
					SecurityCode: "123",
				},
			},
		},
		{
			name:          "service error",
			id:            "test-id",
			mockError:     errors.New("service error"),
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &MockRecordsService{}
			var mockLogger *logger.Logger

			mockService.On("GetCard", mock.Anything, tt.id).Return(tt.mockRecord, tt.mockError)

			handler := NewRecord(mockService, mockLogger)
			err := handler.GetCard(context.Background(), tt.id)

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockService.AssertExpectations(t)
		})
	}
}

func TestRecordHandler_Delete(t *testing.T) {
	tests := []struct {
		name          string
		id            string
		mockError     error
		expectedError bool
	}{
		{
			name: "successful delete",
			id:   "test-id",
		},
		{
			name:          "service error",
			id:            "test-id",
			mockError:     errors.New("service error"),
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := &MockRecordsService{}
			var mockLogger *logger.Logger

			mockService.On("DeleteLogin", mock.Anything, tt.id).Return(tt.mockError)

			handler := NewRecord(mockService, mockLogger)
			err := handler.Delete(context.Background(), tt.id)

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockService.AssertExpectations(t)
		})
	}
}
