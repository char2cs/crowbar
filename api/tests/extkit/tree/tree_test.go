package tree_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"
	"github.com/char2cs/crowbar/api/tests/extkit/redeliver"
	"github.com/char2cs/crowbar/api/tests/extkit/tree"
)

func TestTreeFaultsAreReported(t *testing.T) {
	ctx, sess, subj := fake.Subject(t, model.DupBug)
	subj.Events = []string{"space.opened"}
	err := redeliver.Redeliver(ctx, sess, subj)
	require.ErrorIs(t, err, tree.ErrDuplicate)
}

func TestMain(m *testing.M) {
	world.Main(m)
}
