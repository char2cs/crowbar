package script_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script"
)

func TestExitCode(t *testing.T) {
	zero, three := 0, 3
	tests := []struct {
		name string
		exit script.Exit
		want int
	}{
		{name: "default", exit: script.Exit{}, want: 1},
		{name: "zero", exit: script.Exit{Code: &zero}, want: 0},
		{name: "given", exit: script.Exit{Code: &three}, want: 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.exit.ExitCode())
		})
	}
}
