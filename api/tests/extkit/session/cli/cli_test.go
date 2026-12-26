package cli_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/session/cli"
	"github.com/char2cs/crowbar/api/tests/extkit/session/config"
)

func TestCLIRun(t *testing.T) {
	homeDir, err := config.NewHome(crowbar.ShortDir(t), crowbar.HomeEnvName)
	require.NoError(t, err)
	runner := cli.New(crowbar.Config(t).Binary, homeDir)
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
			result, err := runner.Run(context.Background(), tt.args...)
			require.NoError(t, err)
			require.Equal(t, tt.wantCode, result.Code)
			require.Equal(t, tt.wantErr, result.Stderr)
			require.Contains(t, result.Stdout, tt.wantOut)
		})
	}
}

func TestCLIRunFailsWhenBinaryMissing(t *testing.T) {
	homeDir, err := config.NewHome(crowbar.ShortDir(t), crowbar.HomeEnvName)
	require.NoError(t, err)
	_, err = cli.New("/nonexistent/crowbar", homeDir).Run(context.Background(), "ext")
	require.Error(t, err)
}

func TestMain(m *testing.M) {
	crowbar.Main(m)
}
