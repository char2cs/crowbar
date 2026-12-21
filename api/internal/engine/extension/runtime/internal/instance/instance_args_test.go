package instance

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime/crash"
)

func readStringThenNumber(args []any) (err error) {
	reader := newInstanceArgs(args)
	take[string](reader)
	take[uint32](reader)
	return reader.finish()
}

func verifyArgs(
	t *testing.T,
	args []any,
	want error,
) {
	t.Helper()
	err := readStringThenNumber(args)
	if want == nil {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, want)
}

func TestInstanceArgs(t *testing.T) {
	tests := []struct {
		name string
		args []any
		want error
	}{
		{name: "exact", args: []any{"id", uint32(7)}},
		{name: "missing", args: []any{"id"}, want: crash.ErrArgument},
		{name: "wrong type", args: []any{"id", "seven"}, want: crash.ErrArgument},
		{name: "extra", args: []any{"id", uint32(7), true}, want: crash.ErrArgument},
		{name: "wrong first stops reading", args: []any{1, uint32(7)}, want: crash.ErrArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { verifyArgs(t, tt.args, tt.want) })
	}
}

func TestTakeReturnsValues(t *testing.T) {
	reader := newInstanceArgs([]any{"id", uint32(7)})
	require.Equal(t, "id", take[string](reader))
	require.Equal(t, uint32(7), take[uint32](reader))
	require.NoError(t, reader.finish())
}
