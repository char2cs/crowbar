package world_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/testkit"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/point"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/world"
)

func TestWorld_RefusesASeedItCannotBuild(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		point string
		flag  string
		want  error
	}{
		{name: "space without a repository", point: point.DeleteRepo, flag: fakedaemon.FlagNoRepo, want: world.ErrNoRepo},
		{name: "branch without a thread", point: point.BranchOut, flag: fakedaemon.FlagNoThread, want: world.ErrNoThread},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.ErrorIs(t, testkit.RunPoint(t, tc.point, tc.flag), tc.want)
		})
	}
}
