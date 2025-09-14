package model

import "context"

// Record represents a created record identity.
type Record struct {
	ID   string
	Type RecordType
}

// RecordType enumerates supported record kinds.
type RecordType string

const (
	// RecordTypeLogin is a login/password record.
	RecordTypeLogin RecordType = "login"
	// RecordTypeNote is a plain text note record.
	RecordTypeNote RecordType = "note"
	// RecordTypeCard is a payment card record.
	RecordTypeCard RecordType = "card"
	// RecordTypeBinary is a binary large object record.
	RecordTypeBinary RecordType = "binary"
)

// RecordsService defines operations for manipulating records.
type RecordsService interface {
	CreateLogin(ctx context.Context, params CreateLoginParams) error
	CreateBinary(ctx context.Context, params CreateBinaryParams) error
	CreateNote(ctx context.Context, params CreateNoteParams) error
	CreateCard(ctx context.Context, params CreateCardParams) error
	GetLogin(ctx context.Context, id string) (LoginRecord, error)
	GetBinary(ctx context.Context, id string) (BinaryRecord, error)
	GetNote(ctx context.Context, id string) (NoteRecord, error)
	GetCard(ctx context.Context, id string) (CardRecord, error)
	ListLogins(ctx context.Context) ([]RecordMetadata, error)
	ListBinaries(ctx context.Context) ([]RecordMetadata, error)
	ListNotes(ctx context.Context) ([]RecordMetadata, error)
	ListCards(ctx context.Context) ([]RecordMetadata, error)
	UpdateLogin(ctx context.Context, id string, params CreateLoginParams) error
	UpdateBinary(ctx context.Context, id string, params CreateBinaryParams) error
	UpdateNote(ctx context.Context, id string, params CreateNoteParams) error
	UpdateCard(ctx context.Context, id string, params CreateCardParams) error
	DeleteLogin(ctx context.Context, id string) error
	DeleteBinary(ctx context.Context, id string) error
	DeleteNote(ctx context.Context, id string) error
	DeleteCard(ctx context.Context, id string) error
}

// RecordMetadata describes record attributes and encryption parameters.
type RecordMetadata struct {
	ID                 string
	Name               string
	Description        string
	EncryptedKey       []byte
	Alg                string
	EncryptedChunkSize int
	Type               RecordType
	RequestID          string
}

// RecordData contains metadata and encrypted payload bytes.
type RecordData struct {
	Metadata      RecordMetadata
	EncryptedData []byte
}

// Tombstone represents a deleted record marker.
type Tombstone struct {
	RecordID  string
	DeletedAt int64
}
