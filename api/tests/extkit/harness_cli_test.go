package extkit_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestCLIRun(t *testing.T) {
	home, err := extkit.NewHome(shortDir(t), homeEnvName)
	require.NoError(t, err)
	cli := extkit.NewHarnessCLI(fakeConfig(t).Binary, home)
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string
		wantErr  string
	}{
		{name: "success", args: []string{"ext", "list"}, wantOut: `[{"id":"sample","state":"installed","version":"1.0.0"}]`},
		{name: "non-zero exit is a result", args: []string{"ext", "install", "bad.crowbar-ext"}, wantCode: 10, wantErr: "bad package\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := cli.Run(context.Background(), tt.args...)
			require.NoError(t, err)
			require.Equal(t, tt.wantCode, result.Code)
			require.Equal(t, tt.wantErr, result.Stderr)
			require.Contains(t, result.Stdout, tt.wantOut)
		})
	}
}

func TestCLIRunFailsWhenBinaryMissing(t *testing.T) {
	home, err := extkit.NewHome(shortDir(t), homeEnvName)
	require.NoError(t, err)
	_, err = extkit.NewHarnessCLI("/nonexistent/crowbar", home).Run(context.Background(), "ext")
	require.Error(t, err)
}
