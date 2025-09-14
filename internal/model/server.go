package model

import (
	"context"
	"io"
)

// ServerManager defines operations to communicate with the remote server.
type ServerManager interface {
	CreateRecord(ctx context.Context, meta RecordMetadata, encryptedData []byte) (Record, error)
	CreateRecordStream(ctx context.Context, meta RecordMetadata, chunkSize int, r io.Reader) (Record, error)
	GetRecord(ctx context.Context, recordID string) (RecordData, error)
	GetRecordStream(ctx context.Context, recordID string) (RecordMetadata, io.ReadCloser, error)
	ListRecords(ctx context.Context, t RecordType) ([]RecordMetadata, error)
	ListRecordsSince(ctx context.Context, t RecordType, updatedAfter int64, includeDeleted bool) ([]RecordMetadata, []Tombstone, int64, error)
	DeleteRecord(ctx context.Context, recordID string) error
}
