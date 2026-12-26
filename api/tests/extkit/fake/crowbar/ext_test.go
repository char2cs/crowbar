package crowbar_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
)

func TestExtCommand(t *testing.T) {
	ctx, sess := crowbar.OpenSession(t)
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{name: "install", args: []string{"ext", "install", "sample-1.0.0.crowbar-ext"}, wantStdout: `"id":"sample"`},
		{name: "list", args: []string{"ext", "list"}, wantStdout: `[{"id":"sample"`},
		{name: "a bad package", args: []string{"ext", "install", crowbar.BadPackage}, wantCode: crowbar.BadCode, wantStderr: "bad package"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := sess.CLI().Run(ctx, tt.args...)
			require.NoError(t, err)
			require.Equal(t, tt.wantCode, result.Code)
			require.Contains(t, result.Stdout, tt.wantStdout)
			require.Contains(t, result.Stderr, tt.wantStderr)
		})
	}
}
