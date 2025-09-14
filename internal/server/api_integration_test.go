//go:build integration

package server

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/dtroode/gophkeeper-api/proto"
	"github.com/dtroode/gophkeeper-client/internal/model"
	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc"
)

// MockAPIClient для тестирования без реального сервера
type MockAPIClient struct {
	proto.APIClient
	createRecordFunc       func(ctx context.Context, req *proto.CreateRecordRequest, opts ...grpc.CallOption) (*proto.CreateRecordResponse, error)
	getRecordFunc          func(ctx context.Context, req *proto.GetRecordRequest, opts ...grpc.CallOption) (*proto.GetRecordResponse, error)
	listRecordsFunc        func(ctx context.Context, req *proto.ListRecordsRequest, opts ...grpc.CallOption) (*proto.ListRecordsResponse, error)
	deleteRecordFunc       func(ctx context.Context, req *proto.DeleteRecordRequest, opts ...grpc.CallOption) (*proto.DeleteRecordResponse, error)
	createRecordStreamFunc func(ctx context.Context, opts ...grpc.CallOption) (proto.API_CreateRecordStreamClient, error)
	getRecordStreamFunc    func(ctx context.Context, req *proto.GetRecordStreamRequest, opts ...grpc.CallOption) (proto.API_GetRecordStreamClient, error)
}

func (m *MockAPIClient) CreateRecord(ctx context.Context, req *proto.CreateRecordRequest, opts ...grpc.CallOption) (*proto.CreateRecordResponse, error) {
	if m.createRecordFunc != nil {
		return m.createRecordFunc(ctx, req, opts...)
	}
	return &proto.CreateRecordResponse{RecordId: "test-id"}, nil
}

func (m *MockAPIClient) GetRecord(ctx context.Context, req *proto.GetRecordRequest, opts ...grpc.CallOption) (*proto.GetRecordResponse, error) {
	if m.getRecordFunc != nil {
		return m.getRecordFunc(ctx, req, opts...)
	}
	return &proto.GetRecordResponse{
		Metadata: &proto.RecordMetadata{
			RecordId:     req.RecordId,
			Name:         "test",
			Type:         proto.RecordType_LOGIN,
			EncryptedKey: []byte("key"),
		},
		EncryptedData: []byte("data"),
	}, nil
}

func (m *MockAPIClient) ListRecords(ctx context.Context, req *proto.ListRecordsRequest, opts ...grpc.CallOption) (*proto.ListRecordsResponse, error) {
	if m.listRecordsFunc != nil {
		return m.listRecordsFunc(ctx, req, opts...)
	}
	return &proto.ListRecordsResponse{
		Records: []*proto.RecordMetadata{
			{
				RecordId:     "id1",
				Name:         "test1",
				Type:         proto.RecordType_LOGIN,
				EncryptedKey: []byte("key1"),
			},
		},
		ServerTime: time.Now().Unix(),
	}, nil
}

func (m *MockAPIClient) DeleteRecord(ctx context.Context, req *proto.DeleteRecordRequest, opts ...grpc.CallOption) (*proto.DeleteRecordResponse, error) {
	if m.deleteRecordFunc != nil {
		return m.deleteRecordFunc(ctx, req, opts...)
	}
	return &proto.DeleteRecordResponse{}, nil
}

func (m *MockAPIClient) CreateRecordStream(ctx context.Context, opts ...grpc.CallOption) (proto.API_CreateRecordStreamClient, error) {
	if m.createRecordStreamFunc != nil {
		return m.createRecordStreamFunc(ctx, opts...)
	}
	return &MockCreateRecordStreamClient{}, nil
}

func (m *MockAPIClient) GetRecordStream(ctx context.Context, req *proto.GetRecordStreamRequest, opts ...grpc.CallOption) (proto.API_GetRecordStreamClient, error) {
	if m.getRecordStreamFunc != nil {
		return m.getRecordStreamFunc(ctx, req, opts...)
	}
	return &MockGetRecordStreamClient{}, nil
}

type MockCreateRecordStreamClient struct {
	grpc.ClientStream
	sendFunc  func(req *proto.CreateRecordStreamRequest) error
	closeFunc func() (*proto.CreateRecordStreamResponse, error)
}

func (m *MockCreateRecordStreamClient) Send(req *proto.CreateRecordStreamRequest) error {
	if m.sendFunc != nil {
		return m.sendFunc(req)
	}
	return nil
}

func (m *MockCreateRecordStreamClient) CloseAndRecv() (*proto.CreateRecordStreamResponse, error) {
	if m.closeFunc != nil {
		return m.closeFunc()
	}
	return &proto.CreateRecordStreamResponse{RecordId: "stream-id"}, nil
}

type MockGetRecordStreamClient struct {
	grpc.ClientStream
	recvFunc func() (*proto.GetRecordStreamResponse, error)
}

func (m *MockGetRecordStreamClient) Recv() (*proto.GetRecordStreamResponse, error) {
	if m.recvFunc != nil {
		return m.recvFunc()
	}
	return nil, io.EOF
}

func TestAPI_CreateRecord(t *testing.T) {
	tests := []struct {
		name           string
		meta           model.RecordMetadata
		encryptedData  []byte
		mockResponse   *proto.CreateRecordResponse
		mockError      error
		expectedError  bool
		expectedRecord model.Record
	}{
		{
			name: "successful creation",
			meta: model.RecordMetadata{
				ID:   "test-id",
				Name: "test-record",
				Type: model.RecordTypeLogin,
			},
			encryptedData: []byte("encrypted-data"),
			mockResponse: &proto.CreateRecordResponse{
				RecordId: "created-id",
			},
			expectedRecord: model.Record{
				ID:   "created-id",
				Type: model.RecordTypeLogin,
			},
		},
		{
			name: "creation error",
			meta: model.RecordMetadata{
				ID:   "test-id",
				Name: "test-record",
				Type: model.RecordTypeLogin,
			},
			encryptedData: []byte("encrypted-data"),
			mockError:     assert.AnError,
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockAPIClient{
				createRecordFunc: func(ctx context.Context, req *proto.CreateRecordRequest, opts ...grpc.CallOption) (*proto.CreateRecordResponse, error) {
					assert.Equal(t, tt.meta.Name, req.Metadata.Name)
					assert.Equal(t, tt.encryptedData, req.EncryptedData)
					return tt.mockResponse, tt.mockError
				},
			}

			api := NewAPI(mockClient)
			result, err := api.CreateRecord(context.Background(), tt.meta, tt.encryptedData)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "create record failed")
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedRecord, result)
			}
		})
	}
}

func TestAPI_GetRecord(t *testing.T) {
	tests := []struct {
		name          string
		recordID      string
		mockResponse  *proto.GetRecordResponse
		mockError     error
		expectedError bool
		expectedData  model.RecordData
	}{
		{
			name:     "successful get",
			recordID: "test-id",
			mockResponse: &proto.GetRecordResponse{
				Metadata: &proto.RecordMetadata{
					RecordId:     "test-id",
					Name:         "test-record",
					Type:         proto.RecordType_LOGIN,
					EncryptedKey: []byte("key"),
				},
				EncryptedData: []byte("data"),
			},
			expectedData: model.RecordData{
				Metadata: model.RecordMetadata{
					ID:           "test-id",
					Name:         "test-record",
					Type:         model.RecordTypeLogin,
					EncryptedKey: []byte("key"),
				},
				EncryptedData: []byte("data"),
			},
		},
		{
			name:          "get error",
			recordID:      "test-id",
			mockError:     assert.AnError,
			expectedError: true,
		},
		{
			name:     "binary record requires stream",
			recordID: "test-id",
			mockResponse: &proto.GetRecordResponse{
				Metadata: &proto.RecordMetadata{
					RecordId:     "test-id",
					Name:         "test-record",
					Type:         proto.RecordType_BINARY,
					EncryptedKey: []byte("key"),
				},
				EncryptedData: []byte("data"),
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockAPIClient{
				getRecordFunc: func(ctx context.Context, req *proto.GetRecordRequest, opts ...grpc.CallOption) (*proto.GetRecordResponse, error) {
					assert.Equal(t, tt.recordID, req.RecordId)
					return tt.mockResponse, tt.mockError
				},
			}

			api := NewAPI(mockClient)
			result, err := api.GetRecord(context.Background(), tt.recordID)

			if tt.expectedError {
				assert.Error(t, err)
				if tt.mockResponse != nil && tt.mockResponse.Metadata.Type == proto.RecordType_BINARY {
					assert.Equal(t, model.ErrBinaryRequiresStream, err)
				} else {
					assert.Contains(t, err.Error(), "get record failed")
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedData, result)
			}
		})
	}
}

func TestAPI_ListRecords(t *testing.T) {
	tests := []struct {
		name          string
		recordType    model.RecordType
		mockResponse  *proto.ListRecordsResponse
		mockError     error
		expectedError bool
		expectedCount int
	}{
		{
			name:       "successful list",
			recordType: model.RecordTypeLogin,
			mockResponse: &proto.ListRecordsResponse{
				Records: []*proto.RecordMetadata{
					{
						RecordId:     "id1",
						Name:         "record1",
						Type:         proto.RecordType_LOGIN,
						EncryptedKey: []byte("key1"),
					},
					{
						RecordId:     "id2",
						Name:         "record2",
						Type:         proto.RecordType_LOGIN,
						EncryptedKey: []byte("key2"),
					},
				},
			},
			expectedCount: 2,
		},
		{
			name:          "list error",
			recordType:    model.RecordTypeLogin,
			mockError:     assert.AnError,
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockAPIClient{
				listRecordsFunc: func(ctx context.Context, req *proto.ListRecordsRequest, opts ...grpc.CallOption) (*proto.ListRecordsResponse, error) {
					assert.Equal(t, proto.RecordType_LOGIN, req.TypeFilter)
					return tt.mockResponse, tt.mockError
				},
			}

			api := NewAPI(mockClient)
			result, err := api.ListRecords(context.Background(), tt.recordType)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "list records failed")
			} else {
				assert.NoError(t, err)
				assert.Len(t, result, tt.expectedCount)
				for i, record := range result {
					assert.Equal(t, tt.mockResponse.Records[i].RecordId, record.ID)
					assert.Equal(t, tt.mockResponse.Records[i].Name, record.Name)
				}
			}
		})
	}
}

func TestAPI_ListRecordsSince(t *testing.T) {
	tests := []struct {
		name           string
		recordType     model.RecordType
		updatedAfter   int64
		includeDeleted bool
		mockResponse   *proto.ListRecordsResponse
		mockError      error
		expectedError  bool
		expectedCount  int
	}{
		{
			name:           "successful list with delta",
			recordType:     model.RecordTypeLogin,
			updatedAfter:   1234567890,
			includeDeleted: true,
			mockResponse: &proto.ListRecordsResponse{
				Records: []*proto.RecordMetadata{
					{
						RecordId:     "id1",
						Name:         "record1",
						Type:         proto.RecordType_LOGIN,
						EncryptedKey: []byte("key1"),
					},
				},
				Tombstones: []*proto.Tombstone{
					{
						RecordId:  "deleted-id",
						DeletedAt: 1234567891,
					},
				},
				ServerTime: 1234567892,
			},
			expectedCount: 1,
		},
		{
			name:           "list delta error",
			recordType:     model.RecordTypeLogin,
			updatedAfter:   1234567890,
			includeDeleted: true,
			mockError:      assert.AnError,
			expectedError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockAPIClient{
				listRecordsFunc: func(ctx context.Context, req *proto.ListRecordsRequest, opts ...grpc.CallOption) (*proto.ListRecordsResponse, error) {
					assert.Equal(t, proto.RecordType_LOGIN, req.TypeFilter)
					assert.Equal(t, tt.updatedAfter, req.UpdatedAfter)
					assert.Equal(t, tt.includeDeleted, req.IncludeDeleted)
					return tt.mockResponse, tt.mockError
				},
			}

			api := NewAPI(mockClient)
			records, tombstones, serverTime, err := api.ListRecordsSince(context.Background(), tt.recordType, tt.updatedAfter, tt.includeDeleted)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "list records delta failed")
			} else {
				assert.NoError(t, err)
				assert.Len(t, records, tt.expectedCount)
				assert.Len(t, tombstones, 1)
				assert.Equal(t, int64(1234567892), serverTime)
				assert.Equal(t, "deleted-id", tombstones[0].RecordID)
			}
		})
	}
}

func TestAPI_DeleteRecord(t *testing.T) {
	tests := []struct {
		name          string
		recordID      string
		mockError     error
		expectedError bool
	}{
		{
			name:     "successful delete",
			recordID: "test-id",
		},
		{
			name:          "delete error",
			recordID:      "test-id",
			mockError:     assert.AnError,
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockAPIClient{
				deleteRecordFunc: func(ctx context.Context, req *proto.DeleteRecordRequest, opts ...grpc.CallOption) (*proto.DeleteRecordResponse, error) {
					assert.Equal(t, tt.recordID, req.RecordId)
					return &proto.DeleteRecordResponse{}, tt.mockError
				},
			}

			api := NewAPI(mockClient)
			err := api.DeleteRecord(context.Background(), tt.recordID)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "delete record failed")
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestAPI_CreateRecordStream(t *testing.T) {
	tests := []struct {
		name           string
		meta           model.RecordMetadata
		chunkSize      int
		data           string
		streamError    error
		expectedError  bool
		expectedRecord model.Record
	}{
		{
			name: "successful stream creation",
			meta: model.RecordMetadata{
				ID:   "test-id",
				Name: "test-record",
				Type: model.RecordTypeBinary,
			},
			chunkSize: 10,
			data:      "test data for streaming",
			expectedRecord: model.Record{
				ID:   "stream-id",
				Type: model.RecordTypeBinary,
			},
		},
		{
			name: "stream creation error",
			meta: model.RecordMetadata{
				ID:   "test-id",
				Name: "test-record",
				Type: model.RecordTypeBinary,
			},
			chunkSize:     10,
			data:          "test data",
			streamError:   assert.AnError,
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockAPIClient{
				createRecordStreamFunc: func(ctx context.Context, opts ...grpc.CallOption) (proto.API_CreateRecordStreamClient, error) {
					if tt.streamError != nil {
						return nil, tt.streamError
					}
					return &MockCreateRecordStreamClient{
						sendFunc: func(req *proto.CreateRecordStreamRequest) error {
							return nil
						},
						closeFunc: func() (*proto.CreateRecordStreamResponse, error) {
							return &proto.CreateRecordStreamResponse{RecordId: "stream-id"}, nil
						},
					}, nil
				},
			}

			api := NewAPI(mockClient)
			reader := strings.NewReader(tt.data)
			result, err := api.CreateRecordStream(context.Background(), tt.meta, tt.chunkSize, reader)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "create record stream failed")
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedRecord, result)
			}
		})
	}
}

func TestAPI_GetRecordStream(t *testing.T) {
	tests := []struct {
		name          string
		recordID      string
		streamError   error
		expectedError bool
	}{
		{
			name:     "successful stream get",
			recordID: "test-id",
		},
		{
			name:          "stream get error",
			recordID:      "test-id",
			streamError:   assert.AnError,
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &MockAPIClient{
				getRecordStreamFunc: func(ctx context.Context, req *proto.GetRecordStreamRequest, opts ...grpc.CallOption) (proto.API_GetRecordStreamClient, error) {
					if tt.streamError != nil {
						return nil, tt.streamError
					}
					return &MockGetRecordStreamClient{
						recvFunc: func() (*proto.GetRecordStreamResponse, error) {
							return &proto.GetRecordStreamResponse{
								Response: &proto.GetRecordStreamResponse_Metadata{
									Metadata: &proto.RecordMetadata{
										RecordId:     tt.recordID,
										Name:         "test-record",
										Type:         proto.RecordType_BINARY,
										EncryptedKey: []byte("key"),
									},
								},
							}, nil
						},
					}, nil
				},
			}

			api := NewAPI(mockClient)
			meta, reader, err := api.GetRecordStream(context.Background(), tt.recordID)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "start stream failed")
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, reader)
				assert.Equal(t, tt.recordID, meta.ID)
				assert.Equal(t, "test-record", meta.Name)
				assert.Equal(t, model.RecordTypeBinary, meta.Type)
			}
		})
	}
}

func TestTypeConversions(t *testing.T) {
	tests := []struct {
		name      string
		goType    model.RecordType
		protoType proto.RecordType
	}{
		{"login", model.RecordTypeLogin, proto.RecordType_LOGIN},
		{"note", model.RecordTypeNote, proto.RecordType_NOTE},
		{"card", model.RecordTypeCard, proto.RecordType_CARD},
		{"binary", model.RecordTypeBinary, proto.RecordType_BINARY},
		{"unknown", model.RecordType("unknown"), proto.RecordType_UNKNOWN},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.protoType, typeToProto(tt.goType))
			assert.Equal(t, tt.goType, fromProtoType(tt.protoType))
		})
	}
}

func TestMetadataConversions(t *testing.T) {
	goMeta := model.RecordMetadata{
		ID:                 "test-id",
		Name:               "test-name",
		Description:        "test-description",
		EncryptedKey:       []byte("encrypted-key"),
		Alg:                "AES-256",
		EncryptedChunkSize: 1024,
		Type:               model.RecordTypeLogin,
		RequestID:          "req-123",
	}

	protoMeta := toProtoMeta(goMeta)
	assert.Equal(t, goMeta.ID, protoMeta.RecordId)
	assert.Equal(t, goMeta.Name, protoMeta.Name)
	assert.Equal(t, goMeta.Description, protoMeta.Description)
	assert.Equal(t, goMeta.EncryptedKey, protoMeta.EncryptedKey)
	assert.Equal(t, goMeta.Alg, protoMeta.Alg)
	assert.Equal(t, int64(goMeta.EncryptedChunkSize), protoMeta.ChunkSize)
	assert.Equal(t, proto.RecordType_LOGIN, protoMeta.Type)
	assert.Equal(t, goMeta.RequestID, protoMeta.RequestId)

	convertedBack := fromProtoMeta(protoMeta)
	assert.Equal(t, goMeta, convertedBack)
}

func TestSendChunks(t *testing.T) {
	tests := []struct {
		name        string
		data        string
		chunkSize   int
		expectError bool
	}{
		{
			name:      "small data",
			data:      "hello",
			chunkSize: 10,
		},
		{
			name:      "exact chunk size",
			data:      "1234567890",
			chunkSize: 10,
		},
		{
			name:      "multiple chunks",
			data:      "12345678901234567890",
			chunkSize: 5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := strings.NewReader(tt.data)
			var chunks [][]byte

			err := sendChunks(reader, tt.chunkSize, func(chunk []byte) error {
				chunks = append(chunks, chunk)
				return nil
			})

			assert.NoError(t, err)
			assert.NotEmpty(t, chunks)

			reconstructed := ""
			for _, chunk := range chunks {
				reconstructed += string(chunk)
			}
			assert.Equal(t, tt.data, reconstructed)
		})
	}
}
