package kill_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/fixture"
	"github.com/char2cs/crowbar/api/tests/extkit/install"
	"github.com/char2cs/crowbar/api/tests/extkit/kill"
	"github.com/stretchr/testify/require"
)

func TestKillWriteWithoutUpdatePackage(t *testing.T) {
	ctx, sess, subj := fixture.Subject(t, "")
	subj.Update = ""
	require.ErrorIs(t, kill.Write(ctx, sess, subj), kill.ErrNoUpdate)
}

func TestKillWriteWithoutMigratePackage(t *testing.T) {
	ctx, sess, subj := fixture.Subject(t, "")
	subj.Migrate = ""
	require.ErrorIs(t, kill.Write(ctx, sess, subj), kill.ErrNoMigrate)
}

func TestKillWriteUpdates(t *testing.T) {
	ctx, sess, subj := fixture.Subject(t, "")
	require.NoError(t, kill.Write(ctx, sess, subj))
	held, err := install.List(ctx, sess)
	require.NoError(t, err)
	require.Len(t, held, 1)
	require.Equal(t, "3.0.0", held[0].Version)
}
