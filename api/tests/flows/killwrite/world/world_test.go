package world_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/killwrite/internal/fakedaemon/serving"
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
		{name: "space without a repository", point: point.DeleteRepo, flag: serving.NoRepo, want: world.ErrNoRepo},
		{name: "branch without a thread", point: point.BranchOut, flag: serving.NoThread, want: world.ErrNoThread},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			require.ErrorIs(t, testkit.RunPoint(t, tc.point, tc.flag), tc.want)
		})
	}
}

func TestMain(m *testing.M) {
	os.Exit(testkit.Main(m))
}
