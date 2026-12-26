package limit_test

import (
	"os"
	"path/filepath"
	"testing"

	flowskit "github.com/char2cs/crowbar/api/tests/flows/internal/testkit"

	"github.com/char2cs/crowbar/api/tests/flows/budget/internal/limit"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
)

func TestConfigFromEnv(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "crowbar")
	require.NoError(t, os.WriteFile(binary, nil, 0o600))
	tests := []struct {
		name    string
		env     map[string]string
		want    limit.Config
		wantErr error
	}{
		{name: "not dedicated", env: map[string]string{"CROWBAR_FLOWS_BIN": binary, limit.EnvPackage: "git.crowbar-ext"}, wantErr: limit.ErrNotDedicated},
		{name: "no binary", env: map[string]string{limit.EnvDedicated: "1", limit.EnvPackage: "git.crowbar-ext"}, wantErr: daemon.ErrNoBinary},
		{name: "no package", env: map[string]string{limit.EnvDedicated: "1", "CROWBAR_FLOWS_BIN": binary}, wantErr: limit.ErrNoPackage},
		{name: "no fakes", env: map[string]string{limit.EnvDedicated: "1", "CROWBAR_FLOWS_BIN": binary, limit.EnvPackage: "git.crowbar-ext"}, wantErr: limit.ErrNoFakes},
		{name: "complete", env: map[string]string{limit.EnvDedicated: "1", "CROWBAR_FLOWS_BIN": binary, limit.EnvPackage: "git.crowbar-ext", "CROWBAR_FLOWS_FAKES": "/fakes"}, want: limit.Config{Binary: daemon.Binary{Path: binary}, Package: "git.crowbar-ext", Fakes: "/fakes"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := limit.ConfigFromEnv(flowskit.Environ(tc.env).Get)
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
}
