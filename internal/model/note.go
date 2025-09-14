package model

// CreateNoteParams contains parameters for creating a note record.
type CreateNoteParams struct {
	Name        string
	Description string
	Text        string
}

// NoteRecord represents a decrypted note record with metadata.
type NoteRecord struct {
	Metadata RecordMetadata
	Payload  struct {
		Text string
	}
}
