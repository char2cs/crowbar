package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestOffOnReinstallReclaimsFolders(t *testing.T) {
	ctx, session, subject := fakeSubject(t, "dupreclaim")
	require.ErrorIs(t, session.OffOn(ctx, subject), extkit.ErrNotReclaimed)
}
