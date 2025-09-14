package server

import (
	"context"
	"io"

	"github.com/dtroode/gophkeeper-client/internal/model"
)

// APIAuthAdapter wraps API to automatically attach bearer tokens from session.
type APIAuthAdapter struct {
	base    *API
	session model.SessionStore
}

// NewAPIAuthAdapter creates a new APIAuthAdapter.
func NewAPIAuthAdapter(base *API, session model.SessionStore) *APIAuthAdapter {
	return &APIAuthAdapter{base: base, session: session}
}

// CreateRecord creates a record with bearer authorization.
func (a *APIAuthAdapter) CreateRecord(ctx context.Context, meta model.RecordMetadata, encryptedData []byte) (model.Record, error) {
	ctx = WithBearer(ctx, a.session.GetAccessToken())
	return a.base.CreateRecord(ctx, meta, encryptedData)
}

// CreateRecordStream creates a record via streaming with bearer authorization.
func (a *APIAuthAdapter) CreateRecordStream(ctx context.Context, meta model.RecordMetadata, chunkSize int, r io.Reader) (model.Record, error) {
	ctx = WithBearer(ctx, a.session.GetAccessToken())
	return a.base.CreateRecordStream(ctx, meta, chunkSize, r)
}

// GetRecord retrieves a record with bearer authorization.
func (a *APIAuthAdapter) GetRecord(ctx context.Context, recordID string) (model.RecordData, error) {
	ctx = WithBearer(ctx, a.session.GetAccessToken())
	return a.base.GetRecord(ctx, recordID)
}

// GetRecordStream retrieves a record stream with bearer authorization.
func (a *APIAuthAdapter) GetRecordStream(ctx context.Context, recordID string) (model.RecordMetadata, io.ReadCloser, error) {
	ctx = WithBearer(ctx, a.session.GetAccessToken())
	return a.base.GetRecordStream(ctx, recordID)
}

// ListRecords lists records with bearer authorization.
func (a *APIAuthAdapter) ListRecords(ctx context.Context, t model.RecordType) ([]model.RecordMetadata, error) {
	ctx = WithBearer(ctx, a.session.GetAccessToken())
	return a.base.ListRecords(ctx, t)
}

// ListRecordsSince lists records delta with bearer authorization.
func (a *APIAuthAdapter) ListRecordsSince(ctx context.Context, t model.RecordType, updatedAfter int64, includeDeleted bool) ([]model.RecordMetadata, []model.Tombstone, int64, error) {
	ctx = WithBearer(ctx, a.session.GetAccessToken())
	return a.base.ListRecordsSince(ctx, t, updatedAfter, includeDeleted)
}

// DeleteRecord deletes a record with bearer authorization.
func (a *APIAuthAdapter) DeleteRecord(ctx context.Context, recordID string) error {
	ctx = WithBearer(ctx, a.session.GetAccessToken())
	return a.base.DeleteRecord(ctx, recordID)
}
