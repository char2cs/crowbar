package cursor_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/bus/internal/cursor"
)

func TestInvalidError(
	t *testing.T,
) {
	cause := errors.New("cause")
	tests := []struct {
		name   string
		target error
		want   bool
	}{
		{"sentinel", cursor.ErrInvalid, true},
		{"cause", cause, true},
		{"other", errors.New("other"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := &cursor.InvalidError{Cause: cause}
			require.Equal(t, tt.want, errors.Is(err, tt.target))
			require.Contains(t, err.Error(), "cause")
		})
	}
}
