package encrypter

import (
	"context"
	"fmt"
	"io"

	"github.com/dtroode/gophkeeper-client/internal/model"
)

type Local struct {
	masterKey []byte
	cipher    model.Cipher
}

func NewLocal(masterKey []byte, cipher model.Cipher) *Local {
	return &Local{masterKey: masterKey, cipher: cipher}
}

func (e *Local) SetMasterKey(key []byte) { e.masterKey = key }

func (e *Local) Encrypt(ctx context.Context, data []byte) (model.Encrypted, error) {
	key, err := e.cipher.GenerateKey()
	if err != nil {
		return model.Encrypted{}, fmt.Errorf("failed to generate data key: %w", err)
	}

	encryptedData, err := e.cipher.Encrypt(data, key)
	if err != nil {
		return model.Encrypted{}, fmt.Errorf("failed to encrypt data: %w", err)
	}

	encryptedKey, err := e.cipher.Encrypt(key, e.masterKey)
	if err != nil {
		return model.Encrypted{}, fmt.Errorf("failed to encrypt data key: %w", err)
	}

	alg := e.cipher.GetAlg()

	return model.Encrypted{
		Data: encryptedData,
		Key:  encryptedKey,
		Alg:  alg,
	}, nil
}

func (e *Local) Decrypt(ctx context.Context, encrypted model.Encrypted) ([]byte, error) {
	if e.cipher.GetAlg() != encrypted.Alg {
		return nil, fmt.Errorf("cipher algorithm mismatch: %s != %s", e.cipher.GetAlg(), encrypted.Alg)
	}

	key, err := e.cipher.Decrypt(encrypted.Key, e.masterKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt data key: %w", err)
	}

	decryptedData, err := e.cipher.Decrypt(encrypted.Data, key)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt data: %w", err)
	}

	return decryptedData, nil
}

func (e *Local) EncryptChunks(ctx context.Context, data io.ReadCloser, chunkSize int) (model.EncryptedChunks, error) {
	key, err := e.cipher.GenerateKey()
	if err != nil {
		return model.EncryptedChunks{}, fmt.Errorf("failed to generate data key: %w", err)
	}

	encryptedKey, err := e.cipher.Encrypt(key, e.masterKey)
	if err != nil {
		return model.EncryptedChunks{}, fmt.Errorf("failed to encrypt data key: %w", err)
	}

	encryptedData, encryptedChunkSize, err := e.cipher.EncryptChunks(data, key, chunkSize)
	if err != nil {
		return model.EncryptedChunks{}, fmt.Errorf("failed to encrypt data: %w", err)
	}

	alg := e.cipher.GetAlg()

	return model.EncryptedChunks{
		Data:               encryptedData,
		Key:                encryptedKey,
		Alg:                alg,
		OriginalChunkSize:  chunkSize,
		EncryptedChunkSize: encryptedChunkSize,
	}, nil
}

func (e *Local) DecryptChunks(ctx context.Context, chunks model.EncryptedChunks) (io.ReadCloser, error) {
	if e.cipher.GetAlg() != chunks.Alg {
		return nil, fmt.Errorf("cipher algorithm mismatch: %s != %s", e.cipher.GetAlg(), chunks.Alg)
	}

	key, err := e.cipher.Decrypt(chunks.Key, e.masterKey)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt data key: %w", err)
	}

	decryptedData, err := e.cipher.DecryptChunks(chunks.Data, key, chunks.EncryptedChunkSize)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt data: %w", err)
	}

	return decryptedData, nil
}
