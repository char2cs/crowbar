package cursor_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/cursor"
)

func TestCompare(
	t *testing.T,
) {
	tests := []struct {
		name string
		a, b cursor.Cursor
		want cursor.Order
	}{
		{"equal", cursor.Cursor{"x": 1}, cursor.Cursor{"x": 1}, cursor.Equal},
		{"missing is zero", cursor.Cursor{"x": 0}, cursor.Cursor{}, cursor.Equal},
		{"before", cursor.Cursor{"x": 1}, cursor.Cursor{"x": 2, "y": 1}, cursor.Before},
		{"after", cursor.Cursor{"x": 3, "y": 1}, cursor.Cursor{"x": 2}, cursor.After},
		{"concurrent", cursor.Cursor{"x": 3}, cursor.Cursor{"y": 1}, cursor.Concurrent},
		{"nil", nil, cursor.Cursor{"x": 1}, cursor.Before},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.a.Compare(tt.b))
		})
	}
}
