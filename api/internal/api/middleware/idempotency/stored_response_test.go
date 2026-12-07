package idempotency

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStoredResponseRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		in   storedResponse
	}{
		{"json body", storedResponse{Status: http.StatusCreated, ContentType: "application/json", Body: []byte(`{"a":1}`)}},
		{"empty body", storedResponse{Status: http.StatusNoContent}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := tt.in.encode()
			require.NoError(t, err)

			out, err := decodeResponse(raw)

			require.NoError(t, err)
			assert.Equal(t, tt.in.Status, out.Status)
			assert.Equal(t, tt.in.ContentType, out.ContentType)
			assert.Equal(t, string(tt.in.Body), string(out.Body))
		})
	}
}

func TestDecodeResponseRejectsGarbage(t *testing.T) {
	_, err := decodeResponse([]byte("nope"))

	assert.Error(t, err)
}
