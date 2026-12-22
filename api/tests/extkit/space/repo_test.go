package space_test

import (
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"
	"github.com/char2cs/crowbar/api/tests/extkit/offon"
	"github.com/char2cs/crowbar/api/tests/extkit/space"
)

func TestSeedCreatesRepos(t *testing.T) {
	ctx, sess, subj := fake.Subject(t, "")
	subj.Repos = []string{"alpha", "nested/beta"}
	require.NoError(t, offon.OffOn(ctx, sess, subj))
	state := model.ReadState(t, sess)
	root := state.Roots[state.Spaces[0]]
	for _, repo := range subj.Repos {
		out, err := exec.CommandContext(ctx, "git", "-C", filepath.Join(root, repo), "rev-list", "--count", "HEAD").Output()
		require.NoError(t, err)
		require.Equal(t, "1\n", string(out))
	}
}

func TestSeedRefusesEscapingRepo(t *testing.T) {
	for _, repo := range []string{"../outside", "/abs/path", "a/../../out"} {
		t.Run(repo, func(t *testing.T) {
			ctx, sess, subj := fake.Subject(t, "")
			subj.Repos = []string{repo}
			require.ErrorIs(t, offon.OffOn(ctx, sess, subj), space.ErrRepoEscape)
		})
	}
}
