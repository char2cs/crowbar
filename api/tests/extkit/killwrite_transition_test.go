package extkit_test

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestKillWriteWithoutUpdatePackage(t *testing.T) {
	ctx, session, subject := fakeSubject(t, "")
	subject.Update = ""
	require.NoError(t, session.KillWrite(ctx, subject))
	held, err := session.List(ctx)
	require.NoError(t, err)
	require.Len(t, held, 1)
	require.Equal(t, "1.0.0", held[0].Version)
}

func TestKillWriteUpdates(t *testing.T) {
	ctx, session, subject := fakeSubject(t, "")
	require.NoError(t, session.KillWrite(ctx, subject))
	held, err := session.List(ctx)
	require.NoError(t, err)
	require.Len(t, held, 1)
	require.Equal(t, "2.0.0", held[0].Version)
}
