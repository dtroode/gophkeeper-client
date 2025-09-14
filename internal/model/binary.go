package model

import "io"

// CreateBinaryParams contains parameters for creating a binary record.
type CreateBinaryParams struct {
	Name        string
	Description string
	Data        io.ReadCloser
}

// BinaryRecord represents a decrypted binary record with metadata and reader.
type BinaryRecord struct {
	Metadata RecordMetadata
	Data     io.ReadCloser
}
