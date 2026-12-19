package choice_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
	"github.com/char2cs/crowbar/api/tests/flows/variant/choice"
)

func lookupOf(
	values map[string]string,
) func(string) string {
	return func(name string) string { return values[name] }
}

func TestSettingsFromEnv(t *testing.T) {
	smoke := []kind.ID{
		"UF-ONB-01", "UF-SPC-01", "UF-SPC-02", "UF-THR-01", "UF-THR-03",
		"UF-THR-06", "UF-THR-25", "UF-GIT-05", "UF-TRE-04", "UF-TRE-06",
	}
	tests := []struct {
		name    string
		env     map[string]string
		want    choice.Settings
		wantErr error
	}{
		{
			name: "defaults",
			want: choice.Settings{Mode: choice.ModePullRequest, Shard: choice.WholeSuite(), Repeat: 1, Workers: 4, Version: daemon.V0, Smoke: smoke, Deadline: 12 * time.Minute},
		},
		{
			name: "everything set",
			env: map[string]string{
				choice.EnvMode: "nightly", choice.EnvShard: "2/3", choice.EnvRepeat: "20", choice.EnvWorkers: "8",
				choice.EnvAPI: "v1", choice.EnvJUnit: "out.xml", choice.EnvArtifacts: "art",
				choice.EnvIDs: "UF-THR-01, UF-THR-03", choice.EnvTags: "@real", choice.EnvSmoke: "UF-SPC-01", choice.EnvDeadline: "90s",
			},
			want: choice.Settings{
				Mode: choice.ModeNightly, Shard: choice.Shard{Index: 2, Total: 3}, Repeat: 20, Workers: 8,
				Version: daemon.V1, JUnit: "out.xml", Artifacts: "art",
				IDs: []kind.ID{"UF-THR-01", "UF-THR-03"}, Tags: []kind.Tag{kind.TagReal},
				Smoke: []kind.ID{"UF-SPC-01"}, Deadline: 90 * time.Second,
			},
		},
		{
			name: "nightly deadline default",
			env:  map[string]string{choice.EnvMode: "nightly"},
			want: choice.Settings{Mode: choice.ModeNightly, Shard: choice.WholeSuite(), Repeat: 1, Workers: 4, Version: daemon.V0, Smoke: smoke, Deadline: 40 * time.Minute},
		},
		{name: "bad mode", env: map[string]string{choice.EnvMode: "x"}, wantErr: choice.ErrUnknownMode},
		{name: "bad shard", env: map[string]string{choice.EnvShard: "9/3"}, wantErr: choice.ErrInvalidShard},
		{name: "zero repeat", env: map[string]string{choice.EnvRepeat: "0"}, wantErr: choice.ErrInvalidSetting},
		{name: "text workers", env: map[string]string{choice.EnvWorkers: "many"}, wantErr: choice.ErrInvalidSetting},
		{name: "bad api", env: map[string]string{choice.EnvAPI: "v2"}, wantErr: choice.ErrInvalidSetting},
		{name: "bad id", env: map[string]string{choice.EnvIDs: "THR-1"}, wantErr: choice.ErrInvalidSetting},
		{name: "bad smoke id", env: map[string]string{choice.EnvSmoke: "nope"}, wantErr: choice.ErrInvalidSetting},
		{name: "unknown tag", env: map[string]string{choice.EnvTags: "slow"}, wantErr: choice.ErrInvalidSetting},
		{name: "text deadline", env: map[string]string{choice.EnvDeadline: "soon"}, wantErr: choice.ErrInvalidSetting},
		{name: "negative deadline", env: map[string]string{choice.EnvDeadline: "-1m"}, wantErr: choice.ErrInvalidSetting},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := choice.SettingsFromEnv(lookupOf(tc.env))
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, got)
		})
	}
}
