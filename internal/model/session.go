package model

// SessionStore represents a storage for authentication tokens and master key.
type SessionStore interface {
	GetAccessToken() string
	GetRefreshToken() string
	GetMasterKey() []byte
	SetTokens(accessToken, refreshToken string)
	SetMasterKey(key []byte)
}
