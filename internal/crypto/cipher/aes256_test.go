package cipher

import (
	"bytes"
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAES256_EncryptDecrypt(t *testing.T) {
	c := NewAES256()
	key, err := c.GenerateKey()
	require.NoError(t, err)
	require.Equal(t, 32, len(key))

	pt := []byte("hello world")
	ct, err := c.Encrypt(pt, key)
	require.NoError(t, err)
	got, err := c.Decrypt(ct, key)
	require.NoError(t, err)
	require.Equal(t, pt, got)
}

func TestAES256_EncryptDecrypt_WrongKey(t *testing.T) {
	c := NewAES256()
	key1, _ := c.GenerateKey()
	key2, _ := c.GenerateKey()
	pt := []byte("data")
	ct, err := c.Encrypt(pt, key1)
	require.NoError(t, err)
	_, err = c.Decrypt(ct, key2)
	require.Error(t, err)
}

func TestAES256_Chunked_Roundtrip(t *testing.T) {
	c := NewAES256()
	key, _ := c.GenerateKey()
	data := bytes.Repeat([]byte{1, 2, 3, 4, 5}, 1024)
	r := io.NopCloser(bytes.NewReader(data))

	encR, encChunkSize, err := c.EncryptChunks(r, key, 256)
	require.NoError(t, err)
	encAll, err := io.ReadAll(encR)
	require.NoError(t, err)

	decR, err := c.DecryptChunks(io.NopCloser(bytes.NewReader(encAll)), key, encChunkSize)
	require.NoError(t, err)
	decAll, err := io.ReadAll(decR)
	require.NoError(t, err)
	require.Equal(t, data, decAll)
}
