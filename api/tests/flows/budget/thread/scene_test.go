package thread

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestSceneAwaitsTheProviderRecord(t *testing.T) {
	boom := errors.New("boom")
	written := time.Unix(7, 0)
	tests := []struct {
		name    string
		err     error
		want    time.Time
		wantErr error
	}{
		{name: "the time the provider wrote", want: written},
		{name: "a record that cannot be read", err: boom, wantErr: boom},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			looks := 0
			at, err := scene{}.awaitRecord(context.Background(), "it", "needle", func(
				string,
			) (
				time.Time,
				bool,
				error,
			) {
				looks++
				if looks < 2 {
					return time.Time{}, false, nil
				}
				return tc.want, tc.err == nil, tc.err
			})
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, at)
		})
	}
}
