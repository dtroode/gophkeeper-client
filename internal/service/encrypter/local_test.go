package encrypter

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/dtroode/gophkeeper-client/internal/mocks"
	"github.com/dtroode/gophkeeper-client/internal/model"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestLocal_EncryptDecrypt(t *testing.T) {
	c := &mocks.Cipher{}
	l := NewLocal([]byte("01234567890123456789012345678901"), c)

	c.On("GenerateKey").Return([]byte("keykeykeykeykeykeykeykeykeykeyke"), nil)
	c.On("Encrypt", []byte("data"), []byte("keykeykeykeykeykeykeykeykeykeyke")).Return(append([]byte("NONCE"), []byte("data")...), nil)
	c.On("Encrypt", []byte("keykeykeykeykeykeykeykeykeykeyke"), []byte("01234567890123456789012345678901")).Return([]byte("ENC_KEY"), nil)
	c.On("GetAlg").Return("testalg")
	c.On("Decrypt", append([]byte("NONCE"), []byte("data")...), []byte("keykeykeykeykeykeykeykeykeykeyke")).Return([]byte("data"), nil)
	c.On("Decrypt", []byte("ENC_KEY"), []byte("01234567890123456789012345678901")).Return([]byte("keykeykeykeykeykeykeykeykeykeyke"), nil)

	enc, err := l.Encrypt(context.Background(), []byte("data"))
	require.NoError(t, err)
	out, err := l.Decrypt(context.Background(), enc)
	require.NoError(t, err)
	require.Equal(t, []byte("data"), out)
}

func TestLocal_Chunks(t *testing.T) {
	c := &mocks.Cipher{}
	l := NewLocal([]byte("mk"), c)

	c.On("GenerateKey").Return([]byte("K"), nil)
	c.On("Encrypt", []byte("K"), []byte("mk")).Return([]byte("EK"), nil)
	c.On("EncryptChunks", mock.Anything, []byte("K"), 4).Return(io.NopCloser(bytes.NewReader([]byte("Xhello"))), 20, nil)
	c.On("GetAlg").Return("ALG").Maybe()
	c.On("Decrypt", []byte("EK"), []byte("mk")).Return([]byte("K"), nil)
	c.On("DecryptChunks", mock.Anything, []byte("K"), 20).Return(io.NopCloser(bytes.NewReader([]byte("hello"))), nil)

	enc, err := l.EncryptChunks(context.Background(), io.NopCloser(bytes.NewReader([]byte("hello"))), 4)
	require.NoError(t, err)
	require.Equal(t, 20, enc.EncryptedChunkSize)
	enc.Alg = "ALG"
	dec, err := l.DecryptChunks(context.Background(), enc)
	require.NoError(t, err)
	all, err := io.ReadAll(dec)
	require.NoError(t, err)
	require.Equal(t, []byte("hello"), all)
}

func TestLocal_AlgMismatch(t *testing.T) {
	c := &mocks.Cipher{}
	c.On("GetAlg").Return("ALG")
	l := NewLocal([]byte("mk"), c)
	_, err := l.Decrypt(context.Background(), model.Encrypted{Alg: "wrong"})
	require.Error(t, err)
}
