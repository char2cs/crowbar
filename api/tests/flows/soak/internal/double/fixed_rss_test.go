package double_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/soak/internal/double"
)

func TestFixedRSSAnswersTheSameValueAndError(t *testing.T) {
	errRead := errors.New("unreadable")
	tests := []struct {
		name    string
		kib     int64
		err     error
		wantErr error
	}{
		{"value", 7, nil, nil},
		{"error", 0, errRead, errRead},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := double.FixedRSS(tc.kib, tc.err)(context.Background(), 42)
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.kib, got)
		})
	}
}
