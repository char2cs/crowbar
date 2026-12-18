package killwrite_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite"
	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/behaviour"
)

func TestWorld_RefusesASeedItCannotBuild(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		point string
		flag  string
		want  error
	}{
		{name: "space without a repository", point: killwrite.PointDeleteRepo, flag: behaviour.FlagNoRepo, want: killwrite.ErrNoRepo},
		{name: "branch without a thread", point: killwrite.PointBranchOut, flag: behaviour.FlagNoThread, want: killwrite.ErrNoThread},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.ErrorIs(t, runPoint(t, tc.point, tc.flag), tc.want)
		})
	}
}
