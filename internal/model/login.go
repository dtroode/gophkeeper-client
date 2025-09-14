package model

// CreateLoginParams contains parameters for creating a login record.
type CreateLoginParams struct {
	Name        string
	Description string
	Login       string
	Password    string
	Links       []string
}

// LoginRecord represents a decrypted login record with metadata.
type LoginRecord struct {
	Metadata RecordMetadata
	Payload  struct {
		Login    string
		Password string
		Links    []string
	}
}
