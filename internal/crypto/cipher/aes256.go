package cipher

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
)

// AES256 provides symmetric encryption using AES-256-GCM.
type AES256 struct{}

// NewAES256 creates a new AES256 cipher instance.
func NewAES256() *AES256 {
	return &AES256{}
}

// GenerateKey generates a random 32-byte AES-256 key.
func (c *AES256) GenerateKey() ([]byte, error) {
	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, fmt.Errorf("failed to generate random data for key: %w", err)
	}

	return key, nil
}

// Encrypt encrypts data using AES-256-GCM and prepends the nonce.
func (c *AES256) Encrypt(data, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	nonce := make([]byte, aesgcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("failed to create nonce: %w", err)
	}

	ciphertext := aesgcm.Seal(nonce, nonce, data, nil)
	return ciphertext, nil
}

// Decrypt decrypts data produced by Encrypt using AES-256-GCM.
func (c *AES256) Decrypt(data, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	nonce := data[:aesgcm.NonceSize()]
	plaintext, err := aesgcm.Open(nil, nonce, data[aesgcm.NonceSize():], nil)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt data: %w", err)
	}

	return plaintext, nil
}

// EncryptChunks encrypts a stream in fixed-size chunks. Each chunk has its own nonce.
// Returns an io.ReadCloser of encrypted data and the encrypted chunk size.
func (c *AES256) EncryptChunks(data io.ReadCloser, key []byte, chunkSize int) (io.ReadCloser, int, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create cipher: %w", err)
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create GCM: %w", err)
	}

	encryptedChunkSize := chunkSize + aesgcm.NonceSize() + aesgcm.Overhead()

	reader, writer := io.Pipe()

	go func() {
		defer writer.Close()
		defer data.Close()

		for {
			chunk := make([]byte, chunkSize)
			n, err := data.Read(chunk)

			if n > 0 {
				nonce := make([]byte, aesgcm.NonceSize())
				if _, nonceErr := io.ReadFull(rand.Reader, nonce); nonceErr != nil {
					writer.CloseWithError(fmt.Errorf("failed to create nonce: %w", nonceErr))
					return
				}

				encryptedChunk := aesgcm.Seal(nonce, nonce, chunk[:n], nil)

				if _, writeErr := writer.Write(encryptedChunk); writeErr != nil {
					writer.CloseWithError(fmt.Errorf("failed to write encrypted chunk: %w", writeErr))
					return
				}
			}

			if err == io.EOF {
				break
			}
			if err != nil {
				writer.CloseWithError(fmt.Errorf("failed to read chunk: %w", err))
				return
			}
		}
	}()

	return reader, encryptedChunkSize, nil
}

// DecryptChunks decrypts a stream produced by EncryptChunks.
func (c *AES256) DecryptChunks(data io.ReadCloser, key []byte, encryptedChunkSize int) (io.ReadCloser, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	reader, writer := io.Pipe()

	go func() {
		defer writer.Close()
		defer data.Close()

		for {
			chunk := make([]byte, encryptedChunkSize)
			n, err := data.Read(chunk)

			if n > 0 {
				if n < aesgcm.NonceSize()+aesgcm.Overhead() {
					writer.CloseWithError(fmt.Errorf("chunk too small: %d bytes", n))
					return
				}

				nonce := chunk[:aesgcm.NonceSize()]
				ciphertext := chunk[aesgcm.NonceSize():n]

				plaintext, err := aesgcm.Open(nil, nonce, ciphertext, nil)
				if err != nil {
					writer.CloseWithError(fmt.Errorf("failed to decrypt chunk: %w", err))
					return
				}

				if _, writeErr := writer.Write(plaintext); writeErr != nil {
					writer.CloseWithError(fmt.Errorf("failed to write plaintext: %w", writeErr))
					return
				}
			}

			if err == io.EOF {
				break
			}
			if err != nil {
				writer.CloseWithError(fmt.Errorf("failed to read chunk: %w", err))
				return
			}
		}
	}()

	return reader, nil
}

// GetAlg returns the algorithm identifier used by this cipher.
func (c *AES256) GetAlg() string {
	return "aes256"
}
