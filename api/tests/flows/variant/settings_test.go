package variant_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func lookupOf(
	values map[string]string,
) func(string) string {
	return func(name string) string { return values[name] }
}

func TestSettingsFromEnv(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		want    variant.Settings
		wantErr error
	}{
		{
			name: "defaults",
			want: variant.Settings{Mode: variant.ModePullRequest, Shard: variant.WholeSuite(), Repeat: 1, Workers: 4, Version: engine.V0},
		},
		{
			name: "everything set",
			env: map[string]string{
				variant.EnvMode: "nightly", variant.EnvShard: "2/3", variant.EnvRepeat: "20", variant.EnvWorkers: "8",
				variant.EnvAPI: "v1", variant.EnvJUnit: "out.xml", variant.EnvArtifacts: "art",
			},
			want: variant.Settings{
				Mode: variant.ModeNightly, Shard: variant.Shard{Index: 2, Total: 3}, Repeat: 20, Workers: 8,
				Version: engine.V1, JUnit: "out.xml", Artifacts: "art",
			},
		},
		{name: "bad mode", env: map[string]string{variant.EnvMode: "x"}, wantErr: variant.ErrUnknownMode},
		{name: "bad shard", env: map[string]string{variant.EnvShard: "9/3"}, wantErr: variant.ErrInvalidShard},
		{name: "zero repeat", env: map[string]string{variant.EnvRepeat: "0"}, wantErr: variant.ErrInvalidSetting},
		{name: "text workers", env: map[string]string{variant.EnvWorkers: "many"}, wantErr: variant.ErrInvalidSetting},
		{name: "bad api", env: map[string]string{variant.EnvAPI: "v2"}, wantErr: variant.ErrInvalidSetting},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := variant.SettingsFromEnv(lookupOf(tc.env))
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
}
