package offon_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake"
	"github.com/char2cs/crowbar/api/tests/extkit/offon"
	"github.com/char2cs/crowbar/api/tests/extkit/tree"
)

func TestOffOnReinstallReclaimsFolders(t *testing.T) {
	ctx, sess, subj := fake.Subject(t, "dupreclaim")
	require.ErrorIs(t, offon.OffOn(ctx, sess, subj), tree.ErrNotReclaimed)
}
