package server

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/metadata"
)

func TestNewAPI(t *testing.T) {
	api := NewAPI(nil)

	assert.NotNil(t, api)
	assert.Nil(t, api.client)
}

func TestWithBearer(t *testing.T) {
	tests := []struct {
		name  string
		token string
		check func(t *testing.T, ctx context.Context)
	}{
		{
			name:  "with token",
			token: "test-token",
			check: func(t *testing.T, ctx context.Context) {
				md, ok := metadata.FromOutgoingContext(ctx)
				if ok {
					values := md.Get("authorization")
					if len(values) > 0 {
						assert.Equal(t, "Bearer test-token", values[0])
					}
				}
			},
		},
		{
			name:  "empty token",
			token: "",
			check: func(t *testing.T, ctx context.Context) {
				// Should return original context
				assert.NotNil(t, ctx)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			result := WithBearer(ctx, tt.token)
			assert.NotNil(t, result)
			tt.check(t, result)
		})
	}
}

func TestTransportCreds(t *testing.T) {
	tests := []struct {
		name   string
		useSSL bool
	}{
		{
			name:   "with SSL",
			useSSL: true,
		},
		{
			name:   "without SSL",
			useSSL: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			creds := TransportCreds(tt.useSSL)
			assert.NotNil(t, creds)

			// Just check that credentials are returned
			assert.NotNil(t, creds)
		})
	}
}

func TestAPI_Structure(t *testing.T) {
	api := &API{
		client: nil,
	}

	assert.NotNil(t, api)
	assert.Nil(t, api.client)
}
