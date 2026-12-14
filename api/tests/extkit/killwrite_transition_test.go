package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

func TestKillWriteWithoutUpdatePackage(t *testing.T) {
	ctx, session, subject := fakeSubject(t, "")
	subject.Update = ""
	require.ErrorIs(t, session.KillWrite(ctx, subject), extkit.ErrNoUpdate)
}

func TestKillWriteUpdates(t *testing.T) {
	ctx, session, subject := fakeSubject(t, "")
	require.NoError(t, session.KillWrite(ctx, subject))
	held, err := session.List(ctx)
	require.NoError(t, err)
	require.Len(t, held, 1)
	require.Equal(t, "2.0.0", held[0].Version)
}
