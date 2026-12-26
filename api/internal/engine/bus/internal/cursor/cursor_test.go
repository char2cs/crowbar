package cursor_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/cursor"
)

func TestMerge(
	t *testing.T,
) {
	tests := []struct {
		name string
		a, b cursor.Cursor
		want cursor.Cursor
	}{
		{"max per source", cursor.Cursor{"x": 1, "y": 5}, cursor.Cursor{"x": 3, "z": 2}, cursor.Cursor{"x": 3, "y": 5, "z": 2}},
		{"nil receiver", nil, cursor.Cursor{"x": 1}, cursor.Cursor{"x": 1}},
		{"both empty", nil, nil, cursor.Cursor{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.a.Merge(tt.b))
		})
	}
}

func TestMergeKeepsReceiver(
	t *testing.T,
) {
	a := cursor.Cursor{"x": 1}
	a.Merge(cursor.Cursor{"x": 9})
	require.Equal(t, int64(1), a.Seq("x"))
}
