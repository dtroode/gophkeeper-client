package server

import (
	"bufio"
	"context"
	"fmt"
	"io"

	"github.com/dtroode/gophkeeper-api/proto"
	"github.com/dtroode/gophkeeper-client/internal/model"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

// API is a thin wrapper over generated gRPC client.
type API struct {
	client proto.APIClient
}

// NewAPI creates a new API with the provided gRPC client.
func NewAPI(client proto.APIClient) *API { return &API{client: client} }

// WithBearer returns a context with Authorization header set if token is not empty.
func WithBearer(ctx context.Context, token string) context.Context {
	if token == "" {
		return ctx
	}
	return metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+token)
}

// TransportCreds returns TLS or insecure transport credentials depending on flag.
func TransportCreds(useSSL bool) credentials.TransportCredentials {
	if useSSL {
		return credentials.NewClientTLSFromCert(nil, "")
	}
	return insecure.NewCredentials()
}

// CreateRecord uploads a small encrypted payload and returns created record metadata.
func (s *API) CreateRecord(ctx context.Context, meta model.RecordMetadata, encryptedData []byte) (model.Record, error) {
	resp, err := s.client.CreateRecord(ctx, &proto.CreateRecordRequest{
		Metadata:      toProtoMeta(meta),
		EncryptedData: encryptedData,
	})
	if err != nil {
		return model.Record{}, fmt.Errorf("create record failed: %w", err)
	}
	return model.Record{ID: resp.RecordId, Type: meta.Type}, nil
}

// CreateRecordStream uploads a large encrypted payload using a client stream.
func (s *API) CreateRecordStream(ctx context.Context, meta model.RecordMetadata, chunkSize int, r io.Reader) (model.Record, error) {
	stream, err := s.client.CreateRecordStream(ctx)
	if err != nil {
		return model.Record{}, fmt.Errorf("create record stream failed: %w", err)
	}
	if err := stream.Send(&proto.CreateRecordStreamRequest{Request: &proto.CreateRecordStreamRequest_Metadata{Metadata: toProtoMeta(meta)}}); err != nil {
		return model.Record{}, fmt.Errorf("send metadata failed: %w", err)
	}
	if err := sendChunks(r, chunkSize, func(b []byte) error {
		return stream.Send(&proto.CreateRecordStreamRequest{Request: &proto.CreateRecordStreamRequest_DataChunk{DataChunk: b}})
	}); err != nil {
		return model.Record{}, err
	}
	resp, err := stream.CloseAndRecv()
	if err != nil {
		return model.Record{}, fmt.Errorf("close stream failed: %w", err)
	}
	return model.Record{ID: resp.RecordId, Type: meta.Type}, nil
}

// GetRecord downloads a small encrypted payload by ID.
func (s *API) GetRecord(ctx context.Context, recordID string) (model.RecordData, error) {
	resp, err := s.client.GetRecord(ctx, &proto.GetRecordRequest{RecordId: recordID})
	if err != nil {
		return model.RecordData{}, fmt.Errorf("get record failed: %w", err)
	}
	meta := fromProtoMeta(resp.Metadata)
	if meta.Type == model.RecordTypeBinary {
		return model.RecordData{}, model.ErrBinaryRequiresStream
	}
	return model.RecordData{Metadata: meta, EncryptedData: resp.EncryptedData}, nil
}

// GetRecordStream downloads a large encrypted payload using a server stream.
func (s *API) GetRecordStream(ctx context.Context, recordID string) (model.RecordMetadata, io.ReadCloser, error) {
	stream, err := s.client.GetRecordStream(ctx, &proto.GetRecordStreamRequest{RecordId: recordID})
	if err != nil {
		return model.RecordMetadata{}, nil, fmt.Errorf("start stream failed: %w", err)
	}

	first, err := stream.Recv()
	if err != nil {
		if err == io.EOF {
			return model.RecordMetadata{}, nil, fmt.Errorf("stream closed before metadata")
		}
		return model.RecordMetadata{}, nil, fmt.Errorf("recv failed: %w", err)
	}

	var meta model.RecordMetadata
	switch r := first.Response.(type) {
	case *proto.GetRecordStreamResponse_Metadata:
		meta = fromProtoMeta(r.Metadata)
	case *proto.GetRecordStreamResponse_DataChunk:
		return model.RecordMetadata{}, nil, fmt.Errorf("protocol violation: expected metadata first")
	default:
		return model.RecordMetadata{}, nil, fmt.Errorf("unknown first response type")
	}

	pr, pw := io.Pipe()
	go func() {
		defer pw.Close()
		for {
			resp, err := stream.Recv()
			if err == io.EOF {
				return
			}
			if err != nil {
				pw.CloseWithError(fmt.Errorf("recv failed: %w", err))
				return
			}
			switch r := resp.Response.(type) {
			case *proto.GetRecordStreamResponse_Metadata:
				continue
			case *proto.GetRecordStreamResponse_DataChunk:
				if _, werr := pw.Write(r.DataChunk); werr != nil {
					pw.CloseWithError(fmt.Errorf("write failed: %w", werr))
					return
				}
				if resp.IsLastChunk {
					return
				}
			default:
				pw.CloseWithError(fmt.Errorf("unknown response"))
				return
			}
		}
	}()

	return meta, pr, nil
}

// ListRecords lists record metadata by type.
func (s *API) ListRecords(ctx context.Context, t model.RecordType) ([]model.RecordMetadata, error) {
	resp, err := s.client.ListRecords(ctx, &proto.ListRecordsRequest{TypeFilter: typeToProto(t)})
	if err != nil {
		return nil, fmt.Errorf("list records failed: %w", err)
	}
	out := make([]model.RecordMetadata, 0, len(resp.Records))
	for _, m := range resp.Records {
		out = append(out, fromProtoMeta(m))
	}
	return out, nil
}

// ListRecordsSince lists records updated since a server time and returns tombstones.
func (s *API) ListRecordsSince(ctx context.Context, t model.RecordType, updatedAfter int64, includeDeleted bool) ([]model.RecordMetadata, []model.Tombstone, int64, error) {
	resp, err := s.client.ListRecords(ctx, &proto.ListRecordsRequest{TypeFilter: typeToProto(t), UpdatedAfter: updatedAfter, IncludeDeleted: includeDeleted})
	if err != nil {
		return nil, nil, 0, fmt.Errorf("list records delta failed: %w", err)
	}
	out := make([]model.RecordMetadata, 0, len(resp.Records))
	for _, m := range resp.Records {
		out = append(out, fromProtoMeta(m))
	}
	tombs := make([]model.Tombstone, 0, len(resp.Tombstones))
	for _, t := range resp.Tombstones {
		tombs = append(tombs, model.Tombstone{RecordID: t.RecordId, DeletedAt: t.DeletedAt})
	}
	return out, tombs, resp.ServerTime, nil
}

// DeleteRecord deletes a record by ID.
func (s *API) DeleteRecord(ctx context.Context, recordID string) error {
	_, err := s.client.DeleteRecord(ctx, &proto.DeleteRecordRequest{RecordId: recordID})
	if err != nil {
		return fmt.Errorf("delete record failed: %w", err)
	}
	return nil
}

func typeToProto(t model.RecordType) proto.RecordType {
	switch t {
	case model.RecordTypeLogin:
		return proto.RecordType_LOGIN
	case model.RecordTypeNote:
		return proto.RecordType_NOTE
	case model.RecordTypeCard:
		return proto.RecordType_CARD
	case model.RecordTypeBinary:
		return proto.RecordType_BINARY
	default:
		return proto.RecordType_UNKNOWN
	}
}

func fromProtoType(t proto.RecordType) model.RecordType {
	switch t {
	case proto.RecordType_LOGIN:
		return model.RecordTypeLogin
	case proto.RecordType_NOTE:
		return model.RecordTypeNote
	case proto.RecordType_CARD:
		return model.RecordTypeCard
	case proto.RecordType_BINARY:
		return model.RecordTypeBinary
	default:
		return model.RecordType("unknown")
	}
}

func toProtoMeta(m model.RecordMetadata) *proto.RecordMetadata {
	return &proto.RecordMetadata{
		RecordId:     m.ID,
		Name:         m.Name,
		Description:  m.Description,
		EncryptedKey: m.EncryptedKey,
		Alg:          m.Alg,
		Type:         typeToProto(m.Type),
		ChunkSize:    int64(m.EncryptedChunkSize),
		RequestId:    m.RequestID,
	}
}

func fromProtoMeta(m *proto.RecordMetadata) model.RecordMetadata {
	return model.RecordMetadata{
		ID:                 m.RecordId,
		Name:               m.Name,
		Description:        m.Description,
		EncryptedKey:       m.EncryptedKey,
		Alg:                m.Alg,
		EncryptedChunkSize: int(m.ChunkSize),
		Type:               fromProtoType(m.Type),
		RequestID:          m.RequestId,
	}
}

func sendChunks(r io.Reader, chunkSize int, send func([]byte) error) error {
	br := bufio.NewReaderSize(r, chunkSize*4)
	for {
		buf := make([]byte, chunkSize)
		n, readErr := br.Read(buf)
		if n > 0 {
			if err := send(buf[:n]); err != nil {
				return fmt.Errorf("send chunk failed: %w", err)
			}
		}
		if readErr == io.EOF {
			return nil
		}
		if readErr != nil {
			return fmt.Errorf("read chunk failed: %w", readErr)
		}
	}
}
