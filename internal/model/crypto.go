package model

import (
	"context"
	"io"
)

type Cipher interface {
	GetAlg() string
	GenerateKey() ([]byte, error)
	Encrypt(data, key []byte) ([]byte, error)
	Decrypt(data, key []byte) ([]byte, error)
	EncryptChunks(data io.ReadCloser, key []byte, chunkSize int) (io.ReadCloser, int, error)
	DecryptChunks(data io.ReadCloser, key []byte, encryptedChunkSize int) (io.ReadCloser, error)
}

type Encrypter interface {
	Encrypt(ctx context.Context, data []byte) (encrypted Encrypted, err error)
	EncryptChunks(ctx context.Context, data io.ReadCloser, chunkSize int) (encrypted EncryptedChunks, err error)
	Decrypt(ctx context.Context, encrypted Encrypted) (data []byte, err error)
	DecryptChunks(ctx context.Context, chunks EncryptedChunks) (data io.ReadCloser, err error)
}

type Encrypted struct {
	Data []byte
	Key  []byte
	Alg  string
}

type EncryptedChunks struct {
	Data               io.ReadCloser
	Key                []byte
	Alg                string
	OriginalChunkSize  int
	EncryptedChunkSize int
}
