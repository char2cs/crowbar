package fault_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/fault"
)

func TestRunMountAndUnmountReportFailures(t *testing.T) {
	cases := []struct {
		name string
		run  fault.CommandFunc
		args []string
	}{
		{name: "mount without a source", run: fault.RunMount, args: []string{"--no-such-flag"}},
		{name: "unmount of a stranger", run: fault.RunUnmount, args: []string{"/nonexistent/crowbar/fault"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			output, err := tc.run(context.Background(), tc.args...)

			require.Error(t, err)
			require.NotEmpty(t, output)
		})
	}
}
