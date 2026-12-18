package variant_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

func lookupOf(
	values map[string]string,
) func(string) string {
	return func(name string) string { return values[name] }
}

func TestSettingsFromEnv(t *testing.T) {
	smoke := []scenario.ID{
		"UF-ONB-01", "UF-SPC-01", "UF-SPC-02", "UF-THR-01", "UF-THR-03",
		"UF-THR-06", "UF-THR-25", "UF-GIT-05", "UF-TRE-04", "UF-TRE-06",
	}
	tests := []struct {
		name    string
		env     map[string]string
		want    variant.Settings
		wantErr error
	}{
		{
			name: "defaults",
			want: variant.Settings{Mode: variant.ModePullRequest, Shard: variant.WholeSuite(), Repeat: 1, Workers: 4, Version: daemon.V0, Smoke: smoke, Deadline: 12 * time.Minute},
		},
		{
			name: "everything set",
			env: map[string]string{
				variant.EnvMode: "nightly", variant.EnvShard: "2/3", variant.EnvRepeat: "20", variant.EnvWorkers: "8",
				variant.EnvAPI: "v1", variant.EnvJUnit: "out.xml", variant.EnvArtifacts: "art",
				variant.EnvIDs: "UF-THR-01, UF-THR-03", variant.EnvTags: "@real", variant.EnvSmoke: "UF-SPC-01", variant.EnvDeadline: "90s",
			},
			want: variant.Settings{
				Mode: variant.ModeNightly, Shard: variant.Shard{Index: 2, Total: 3}, Repeat: 20, Workers: 8,
				Version: daemon.V1, JUnit: "out.xml", Artifacts: "art",
				IDs: []scenario.ID{"UF-THR-01", "UF-THR-03"}, Tags: []scenario.Tag{scenario.TagReal},
				Smoke: []scenario.ID{"UF-SPC-01"}, Deadline: 90 * time.Second,
			},
		},
		{
			name: "nightly deadline default",
			env:  map[string]string{variant.EnvMode: "nightly"},
			want: variant.Settings{Mode: variant.ModeNightly, Shard: variant.WholeSuite(), Repeat: 1, Workers: 4, Version: daemon.V0, Smoke: smoke, Deadline: 40 * time.Minute},
		},
		{name: "bad mode", env: map[string]string{variant.EnvMode: "x"}, wantErr: variant.ErrUnknownMode},
		{name: "bad shard", env: map[string]string{variant.EnvShard: "9/3"}, wantErr: variant.ErrInvalidShard},
		{name: "zero repeat", env: map[string]string{variant.EnvRepeat: "0"}, wantErr: variant.ErrInvalidSetting},
		{name: "text workers", env: map[string]string{variant.EnvWorkers: "many"}, wantErr: variant.ErrInvalidSetting},
		{name: "bad api", env: map[string]string{variant.EnvAPI: "v2"}, wantErr: variant.ErrInvalidSetting},
		{name: "bad id", env: map[string]string{variant.EnvIDs: "THR-1"}, wantErr: variant.ErrInvalidSetting},
		{name: "bad smoke id", env: map[string]string{variant.EnvSmoke: "nope"}, wantErr: variant.ErrInvalidSetting},
		{name: "unknown tag", env: map[string]string{variant.EnvTags: "slow"}, wantErr: variant.ErrInvalidSetting},
		{name: "text deadline", env: map[string]string{variant.EnvDeadline: "soon"}, wantErr: variant.ErrInvalidSetting},
		{name: "negative deadline", env: map[string]string{variant.EnvDeadline: "-1m"}, wantErr: variant.ErrInvalidSetting},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := variant.SettingsFromEnv(lookupOf(tc.env))
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
}
