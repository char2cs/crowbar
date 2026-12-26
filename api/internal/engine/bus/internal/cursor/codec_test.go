package cursor_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/cursor"
)

func TestEncodeDecode(
	t *testing.T,
) {
	tests := []struct {
		name string
		in   cursor.Cursor
	}{
		{"several sources", cursor.Cursor{"folder": 7, "agents": 12}},
		{"empty", cursor.Cursor{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := cursor.Decode(tt.in.Encode())
			require.NoError(t, err)
			require.Equal(t, tt.in, got)
		})
	}
}

func TestDecodeRejects(
	t *testing.T,
) {
	tests := []struct {
		name  string
		token string
	}{
		{"not base64", "!!!"},
		{"not json", "bm90LWpzb24"},
		{"negative", cursor.Cursor{"x": -1}.Encode()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := cursor.Decode(tt.token)
			require.ErrorIs(t, err, cursor.ErrInvalid)
		})
	}
}
