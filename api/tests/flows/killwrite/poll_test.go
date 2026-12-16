package killwrite

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

var errCheck = errors.New("check failed")

func TestUntil(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		checks []func() (bool, error)
		want   error
		calls  int
	}{
		{name: "done at once", checks: []func() (bool, error){func() (bool, error) { return true, nil }}, calls: 1},
		{name: "done on the second check", checks: []func() (bool, error){
			func() (bool, error) { return false, nil },
			func() (bool, error) { return true, nil },
		}, calls: 2},
		{name: "error stops the wait", checks: []func() (bool, error){func() (bool, error) { return false, errCheck }}, want: errCheck, calls: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			calls := 0
			err := until(t.Context(), func(context.Context) (bool, error) {
				calls++
				return tc.checks[calls-1]()
			})
			require.ErrorIs(t, err, tc.want)
			require.Equal(t, tc.calls, calls)
		})
	}
}
