package extension_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

func TestExitOf(t *testing.T) {
	tests := []struct {
		name    string
		message string
		want    int
	}{
		{name: "still on", message: extension.ErrStillOn.Error() + ": demo", want: 15},
		{name: "bundled", message: extension.ErrBundled.Error() + ": git", want: 16},
		{name: "unknown", message: "boom", want: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, extension.ExitOf(tc.message))
		})
	}
	require.Equal(t, "git", extension.BundledID.String())
}
