package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExitError(t *testing.T) {
	tests := []struct {
		name string
		code int
		want string
	}{
		{name: "failure", code: 3, want: "exit with code 3"},
		{name: "clean", code: 0, want: "exit with code 0"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := error(ExitError{Code: tc.code})
			require.Equal(t, tc.want, err.Error())
			var exit ExitError
			require.ErrorAs(t, err, &exit)
			require.Equal(t, tc.code, exit.Code)
			require.ErrorIs(t, err, ErrExit)
		})
	}
}
