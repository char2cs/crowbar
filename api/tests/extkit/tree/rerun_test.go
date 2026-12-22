package tree_test

import (
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/fixture"
	"github.com/char2cs/crowbar/api/tests/extkit/redeliver"
	"github.com/char2cs/crowbar/api/tests/extkit/tree"
	"github.com/stretchr/testify/require"
)

func TestTreeFaultsAreReported(t *testing.T) {
	ctx, sess, subj := fixture.Subject(t, model.DupBug)
	subj.Events = []string{"space.opened"}
	err := redeliver.Redeliver(ctx, sess, subj)
	require.ErrorIs(t, err, tree.ErrDuplicate)
}
