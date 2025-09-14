package model

// CreateCardParams contains parameters for creating a card record.
type CreateCardParams struct {
	Name            string
	Description     string
	CardholderName  string
	Number          string
	Brand           string
	ExpirationMonth int
	ExpirationYear  int
	SecurityCode    string
}

// CardRecord represents a decrypted card record with metadata.
type CardRecord struct {
	Metadata RecordMetadata
	Payload  struct {
		CardholderName  string
		Number          string
		Brand           string
		ExpirationMonth int
		ExpirationYear  int
		SecurityCode    string
	}
}
