package sync

import (
	"testing"

	"github.com/dtroode/gophkeeper-client/internal/model"
	"github.com/stretchr/testify/assert"
)

func TestNewEngine(t *testing.T) {
	engine := NewEngine(nil)

	assert.NotNil(t, engine)
	assert.Nil(t, engine.server)
	assert.NotNil(t, engine.lastSyncAt)

	// Check that all record types are initialized
	assert.Equal(t, int64(0), engine.lastSyncAt[model.RecordTypeLogin])
	assert.Equal(t, int64(0), engine.lastSyncAt[model.RecordTypeNote])
	assert.Equal(t, int64(0), engine.lastSyncAt[model.RecordTypeCard])
	assert.Equal(t, int64(0), engine.lastSyncAt[model.RecordTypeBinary])
}

func TestEngine_Structure(t *testing.T) {
	lastSyncAt := map[model.RecordType]int64{
		model.RecordTypeLogin: 123456,
		model.RecordTypeNote:  789012,
	}

	engine := &Engine{
		server:     nil,
		lastSyncAt: lastSyncAt,
	}

	assert.NotNil(t, engine)
	assert.Nil(t, engine.server)
	assert.Equal(t, lastSyncAt, engine.lastSyncAt)
}

func TestSyncStats_Structure(t *testing.T) {
	fetched := map[model.RecordType]int{
		model.RecordTypeLogin: 5,
		model.RecordTypeNote:  3,
	}
	deleted := map[model.RecordType]int{
		model.RecordTypeCard: 2,
	}

	stats := SyncStats{
		Fetched: fetched,
		Deleted: deleted,
	}

	assert.Equal(t, fetched, stats.Fetched)
	assert.Equal(t, deleted, stats.Deleted)
}
