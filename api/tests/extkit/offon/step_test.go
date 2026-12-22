package offon_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/fixture"
	"github.com/char2cs/crowbar/api/tests/extkit/offon"
	"github.com/char2cs/crowbar/api/tests/extkit/tree"
	"github.com/stretchr/testify/require"
)

func TestOffOnReinstallReclaimsFolders(t *testing.T) {
	ctx, sess, subj := fixture.Subject(t, "dupreclaim")
	require.ErrorIs(t, offon.OffOn(ctx, sess, subj), tree.ErrNotReclaimed)
}
