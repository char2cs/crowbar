package config_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit/config"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/home"
	"github.com/stretchr/testify/require"
)

func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		env     map[string]string
		homeEnv string
		want    config.Config
		wantErr error
	}{
		{
			name:    "flags",
			homeEnv: crowbar.HomeEnvName,
			args:    []string{"-test.v", "-extension=a.crowbar-ext", "--crowbar=/bin/crowbar"},
			want:    config.Config{Binary: "/bin/crowbar", Package: "a.crowbar-ext", HomeEnv: crowbar.HomeEnvName},
		},
		{
			name:    "separate values and environment binary",
			homeEnv: crowbar.HomeEnvName,
			args:    []string{"-extension", "a.crowbar-ext"},
			env:     map[string]string{"CROWBAR_EXTKIT_BIN": " /env/crowbar "},
			want:    config.Config{Binary: "/env/crowbar", Package: "a.crowbar-ext", HomeEnv: crowbar.HomeEnvName},
		},
		{
			name:    "no binary",
			homeEnv: crowbar.HomeEnvName,
			args:    []string{"-extension=a.crowbar-ext"},
			wantErr: config.ErrNoBinary,
		},
		{
			name:    "no package",
			homeEnv: crowbar.HomeEnvName,
			args:    []string{"-crowbar=/bin/crowbar"},
			wantErr: config.ErrNoPackage,
		},
		{
			name:    "no home env",
			args:    []string{"-extension=a.crowbar-ext", "-crowbar=/bin/crowbar"},
			wantErr: home.ErrNoHomeEnv,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireLoad(t, tt.args, tt.env, tt.homeEnv, tt.want, tt.wantErr)
		})
	}
}

func requireLoad(
	t *testing.T,
	args []string,
	env map[string]string,
	homeEnv string,
	want config.Config,
	wantErr error,
) {
	t.Helper()
	got, err := config.LoadConfig(args, func(key string) string { return env[key] }, homeEnv)
	require.ErrorIs(t, err, wantErr)
	require.Equal(t, want, got)
}
