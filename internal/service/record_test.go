package service

import (
	"context"
	"errors"
	"io"
	"testing"

	"github.com/dtroode/gophkeeper-client/internal/model"
	"github.com/dtroode/gophkeeper-client/pkg/workerpool"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockEncrypter для тестирования
type MockEncrypter struct {
	mock.Mock
}

func (m *MockEncrypter) Encrypt(ctx context.Context, data []byte) (model.Encrypted, error) {
	args := m.Called(ctx, data)
	return args.Get(0).(model.Encrypted), args.Error(1)
}

func (m *MockEncrypter) EncryptChunks(ctx context.Context, data io.ReadCloser, chunkSize int) (model.EncryptedChunks, error) {
	args := m.Called(ctx, data, chunkSize)
	return args.Get(0).(model.EncryptedChunks), args.Error(1)
}

func (m *MockEncrypter) Decrypt(ctx context.Context, encrypted model.Encrypted) ([]byte, error) {
	args := m.Called(ctx, encrypted)
	return args.Get(0).([]byte), args.Error(1)
}

func (m *MockEncrypter) DecryptChunks(ctx context.Context, chunks model.EncryptedChunks) (io.ReadCloser, error) {
	args := m.Called(ctx, chunks)
	return args.Get(0).(io.ReadCloser), args.Error(1)
}

// MockServerManager для тестирования
type MockServerManager struct {
	mock.Mock
}

func (m *MockServerManager) CreateRecord(ctx context.Context, meta model.RecordMetadata, encryptedData []byte) (model.Record, error) {
	args := m.Called(ctx, meta, encryptedData)
	return args.Get(0).(model.Record), args.Error(1)
}

func (m *MockServerManager) CreateRecordStream(ctx context.Context, meta model.RecordMetadata, chunkSize int, r io.Reader) (model.Record, error) {
	args := m.Called(ctx, meta, chunkSize, r)
	return args.Get(0).(model.Record), args.Error(1)
}

func (m *MockServerManager) GetRecord(ctx context.Context, recordID string) (model.RecordData, error) {
	args := m.Called(ctx, recordID)
	return args.Get(0).(model.RecordData), args.Error(1)
}

func (m *MockServerManager) GetRecordStream(ctx context.Context, recordID string) (model.RecordMetadata, io.ReadCloser, error) {
	args := m.Called(ctx, recordID)
	return args.Get(0).(model.RecordMetadata), args.Get(1).(io.ReadCloser), args.Error(2)
}

func (m *MockServerManager) ListRecords(ctx context.Context, t model.RecordType) ([]model.RecordMetadata, error) {
	args := m.Called(ctx, t)
	return args.Get(0).([]model.RecordMetadata), args.Error(1)
}

func (m *MockServerManager) ListRecordsSince(ctx context.Context, t model.RecordType, updatedAfter int64, includeDeleted bool) ([]model.RecordMetadata, []model.Tombstone, int64, error) {
	args := m.Called(ctx, t, updatedAfter, includeDeleted)
	return args.Get(0).([]model.RecordMetadata), args.Get(1).([]model.Tombstone), args.Get(2).(int64), args.Error(3)
}

func (m *MockServerManager) DeleteRecord(ctx context.Context, recordID string) error {
	args := m.Called(ctx, recordID)
	return args.Error(0)
}

// MockWorkerPool для тестирования
type MockWorkerPool struct {
	mock.Mock
}

func (m *MockWorkerPool) Submit(job func()) error {
	args := m.Called(job)
	return args.Error(0)
}

func (m *MockWorkerPool) Start() {
	m.Called()
}

func (m *MockWorkerPool) Close() {
	m.Called()
}

func TestNewRecord(t *testing.T) {
	mockEncrypter := &MockEncrypter{}
	mockServerManager := &MockServerManager{}
	workerPool := workerpool.NewPool(1, 10)
	workerPool.Start()
	defer workerPool.Close()
	chunkSize := 1024

	record := NewRecord(mockEncrypter, mockServerManager, workerPool, chunkSize)

	assert.NotNil(t, record)
	assert.Equal(t, mockEncrypter, record.encrypter)
	assert.Equal(t, mockServerManager, record.serverManager)
	assert.Equal(t, workerPool, record.workerPool)
	assert.Equal(t, chunkSize, record.chunkSize)
}

func TestRecord_CreateLogin(t *testing.T) {
	tests := []struct {
		name          string
		params        model.CreateLoginParams
		encryptResult model.Encrypted
		encryptError  error
		createResult  model.Record
		createError   error
		expectedError bool
	}{
		{
			name: "successful creation",
			params: model.CreateLoginParams{
				Name:        "test-login",
				Description: "test description",
				Login:       "testuser",
				Password:    "testpass",
				Links:       []string{"https://example.com"},
			},
			encryptResult: model.Encrypted{
				Data: []byte("encrypted-data"),
				Key:  []byte("encrypted-key"),
				Alg:  "AES-256",
			},
			createResult: model.Record{
				ID:   "created-id",
				Type: model.RecordTypeLogin,
			},
		},
		{
			name: "encryption error",
			params: model.CreateLoginParams{
				Name:     "test-login",
				Login:    "testuser",
				Password: "testpass",
			},
			encryptError:  errors.New("encryption failed"),
			expectedError: true,
		},
		{
			name: "server creation error",
			params: model.CreateLoginParams{
				Name:     "test-login",
				Login:    "testuser",
				Password: "testpass",
			},
			encryptResult: model.Encrypted{
				Data: []byte("encrypted-data"),
				Key:  []byte("encrypted-key"),
				Alg:  "AES-256",
			},
			createError:   errors.New("server error"),
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockEncrypter := &MockEncrypter{}
			mockServerManager := &MockServerManager{}
			workerPool := workerpool.NewPool(1, 10)
			workerPool.Start()
			defer workerPool.Close()

			mockEncrypter.On("Encrypt", mock.Anything, mock.AnythingOfType("[]uint8")).Return(tt.encryptResult, tt.encryptError)
			if tt.encryptError == nil {
				mockServerManager.On("CreateRecord", mock.Anything, mock.AnythingOfType("model.RecordMetadata"), mock.AnythingOfType("[]uint8")).Return(tt.createResult, tt.createError)
			}

			record := NewRecord(mockEncrypter, mockServerManager, workerPool, 1024)
			err := record.CreateLogin(context.Background(), tt.params)

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockEncrypter.AssertExpectations(t)
			if tt.encryptError == nil {
				mockServerManager.AssertExpectations(t)
			}
		})
	}
}

func TestRecord_GetLogin(t *testing.T) {
	tests := []struct {
		name           string
		id             string
		serverData     model.RecordData
		serverError    error
		decryptData    []byte
		decryptError   error
		expectedRecord model.LoginRecord
		expectedError  bool
	}{
		{
			name: "successful get",
			id:   "test-id",
			serverData: model.RecordData{
				Metadata: model.RecordMetadata{
					ID:   "test-id",
					Name: "test-login",
					Type: model.RecordTypeLogin,
				},
				EncryptedData: []byte("encrypted-data"),
			},
			decryptData: []byte(`{"login":"testuser","password":"testpass","links":["https://example.com"]}`),
			expectedRecord: model.LoginRecord{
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
			name:          "server error",
			id:            "test-id",
			serverError:   errors.New("server error"),
			expectedError: true,
		},
		{
			name: "decrypt error",
			id:   "test-id",
			serverData: model.RecordData{
				Metadata: model.RecordMetadata{
					ID:   "test-id",
					Name: "test-login",
					Type: model.RecordTypeLogin,
				},
				EncryptedData: []byte("encrypted-data"),
			},
			decryptError:  errors.New("decrypt error"),
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockEncrypter := &MockEncrypter{}
			mockServerManager := &MockServerManager{}
			workerPool := workerpool.NewPool(1, 10)
			workerPool.Start()
			defer workerPool.Close()

			mockServerManager.On("GetRecord", mock.Anything, tt.id).Return(tt.serverData, tt.serverError)
			if tt.serverError == nil {
				mockEncrypter.On("Decrypt", mock.Anything, mock.AnythingOfType("model.Encrypted")).Return(tt.decryptData, tt.decryptError)
			}

			record := NewRecord(mockEncrypter, mockServerManager, workerPool, 1024)
			result, err := record.GetLogin(context.Background(), tt.id)

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedRecord, result)
			}

		})
	}
}

func TestRecord_ListLogins(t *testing.T) {
	tests := []struct {
		name          string
		serverRecords []model.RecordMetadata
		serverError   error
		expectedError bool
	}{
		{
			name: "successful list",
			serverRecords: []model.RecordMetadata{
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
			name:          "server error",
			serverError:   errors.New("server error"),
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockEncrypter := &MockEncrypter{}
			mockServerManager := &MockServerManager{}
			workerPool := workerpool.NewPool(1, 10)
			workerPool.Start()
			defer workerPool.Close()

			mockServerManager.On("ListRecords", mock.Anything, model.RecordTypeLogin).Return(tt.serverRecords, tt.serverError)

			record := NewRecord(mockEncrypter, mockServerManager, workerPool, 1024)
			result, err := record.ListLogins(context.Background())

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.serverRecords, result)
			}

			mockServerManager.AssertExpectations(t)
		})
	}
}

func TestRecord_DeleteLogin(t *testing.T) {
	tests := []struct {
		name          string
		id            string
		serverError   error
		expectedError bool
	}{
		{
			name: "successful delete",
			id:   "test-id",
		},
		{
			name:          "server error",
			id:            "test-id",
			serverError:   errors.New("server error"),
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockEncrypter := &MockEncrypter{}
			mockServerManager := &MockServerManager{}
			workerPool := workerpool.NewPool(1, 10)
			workerPool.Start()
			defer workerPool.Close()

			mockServerManager.On("DeleteRecord", mock.Anything, tt.id).Return(tt.serverError)

			record := NewRecord(mockEncrypter, mockServerManager, workerPool, 1024)
			err := record.DeleteLogin(context.Background(), tt.id)

			if tt.expectedError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			mockServerManager.AssertExpectations(t)
		})
	}
}
