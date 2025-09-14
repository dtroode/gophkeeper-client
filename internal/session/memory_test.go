package session

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInMemory_Basic(t *testing.T) {
	s := NewInMemory()
	require.Empty(t, s.GetAccessToken())
	require.Empty(t, s.GetRefreshToken())
	require.Nil(t, s.GetMasterKey())

	s.SetTokens("a", "r")
	s.SetMasterKey([]byte{1, 2, 3})
	require.Equal(t, "a", s.GetAccessToken())
	require.Equal(t, "r", s.GetRefreshToken())
	require.Equal(t, []byte{1, 2, 3}, s.GetMasterKey())
}
