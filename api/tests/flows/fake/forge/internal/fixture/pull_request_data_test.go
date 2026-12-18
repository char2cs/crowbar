package fixture

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPullRequestDataIdentity(t *testing.T) {
	tests := []struct {
		name string
		data PullRequestData
		want forgeUser
	}{
		{name: "seed identity without a user", want: forgeUser{Login: "crowbar-seed", Name: "Crowbar Seed"}},
		{
			name: "fixture user",
			data: PullRequestData{User: &forgeUser{Login: "rig", Name: "Rig", AvatarURL: "a"}},
			want: forgeUser{Login: "rig", Name: "Rig", AvatarURL: "a"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, tt.data.Identity())
		})
	}
}
