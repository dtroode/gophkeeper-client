package sync

import (
	"context"

	"github.com/dtroode/gophkeeper-client/internal/model"
)

// Engine performs incremental synchronization by record type.
type Engine struct {
	server     model.ServerManager
	lastSyncAt map[model.RecordType]int64
}

// SyncStats represents statistics of a sync run.
type SyncStats struct {
	Fetched map[model.RecordType]int
	Deleted map[model.RecordType]int
}

// NewEngine creates a new sync Engine with initial cursors.
func NewEngine(server model.ServerManager) *Engine {
	return &Engine{
		server: server,
		lastSyncAt: map[model.RecordType]int64{
			model.RecordTypeLogin:  0,
			model.RecordTypeNote:   0,
			model.RecordTypeCard:   0,
			model.RecordTypeBinary: 0,
		},
	}
}

// SyncAll synchronizes all supported record types.
func (e *Engine) SyncAll(ctx context.Context) (SyncStats, error) {
	types := []model.RecordType{
		model.RecordTypeLogin,
		model.RecordTypeNote,
		model.RecordTypeCard,
		model.RecordTypeBinary,
	}
	return e.SyncTypes(ctx, types)
}

// SyncTypes synchronizes provided record types and updates internal cursors.
func (e *Engine) SyncTypes(ctx context.Context, types []model.RecordType) (SyncStats, error) {
	stats := SyncStats{Fetched: map[model.RecordType]int{}, Deleted: map[model.RecordType]int{}}
	for _, t := range types {
		records, tombs, serverTime, err := e.server.ListRecordsSince(ctx, t, e.lastSyncAt[t], true)
		if err != nil {
			return SyncStats{}, err
		}
		// Here we would apply records/tombstones to local storage/cache.
		// For MVP infra, we just record counts and advance the cursor.
		stats.Fetched[t] = len(records)
		stats.Deleted[t] = len(tombs)
		e.lastSyncAt[t] = serverTime
	}
	return stats, nil
}
