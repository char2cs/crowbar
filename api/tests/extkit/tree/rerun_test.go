package tree_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/fixture"
	"github.com/char2cs/crowbar/api/tests/extkit/redeliver"
	"github.com/char2cs/crowbar/api/tests/extkit/tree"
)

func TestTreeFaultsAreReported(t *testing.T) {
	ctx, sess, subj := fixture.Subject(t, model.DupBug)
	subj.Events = []string{"space.opened"}
	err := redeliver.Redeliver(ctx, sess, subj)
	require.ErrorIs(t, err, tree.ErrDuplicate)
}
