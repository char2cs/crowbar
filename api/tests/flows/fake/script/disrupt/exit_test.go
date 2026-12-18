package disrupt_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/flows/fake/script/disrupt"

	"github.com/stretchr/testify/require"
)

func TestExitCode(t *testing.T) {
	zero, three := 0, 3
	tests := []struct {
		name string
		exit disrupt.Exit
		want int
	}{
		{name: "default", exit: disrupt.Exit{}, want: 1},
		{name: "zero", exit: disrupt.Exit{Code: &zero}, want: 0},
		{name: "given", exit: disrupt.Exit{Code: &three}, want: 3},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, tc.exit.ExitCode())
		})
	}
}
