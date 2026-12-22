package killwrite_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake/fixture"
	"github.com/char2cs/crowbar/api/tests/extkit/install"
	"github.com/char2cs/crowbar/api/tests/extkit/killwrite"
)

func TestKillWriteWithoutUpdatePackage(t *testing.T) {
	ctx, sess, subj := fixture.Subject(t, "")
	subj.Update = ""
	require.ErrorIs(t, killwrite.Write(ctx, sess, subj), killwrite.ErrNoUpdate)
}

func TestKillWriteWithoutMigratePackage(t *testing.T) {
	ctx, sess, subj := fixture.Subject(t, "")
	subj.Migrate = ""
	require.ErrorIs(t, killwrite.Write(ctx, sess, subj), killwrite.ErrNoMigrate)
}

func TestKillWriteUpdates(t *testing.T) {
	ctx, sess, subj := fixture.Subject(t, "")
	require.NoError(t, killwrite.Write(ctx, sess, subj))
	held, err := install.List(ctx, sess)
	require.NoError(t, err)
	require.Len(t, held, 1)
	require.Equal(t, "3.0.0", held[0].Version)
}
