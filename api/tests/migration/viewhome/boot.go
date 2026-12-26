package viewhome

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/session"
)

func BootLegacy(
	t *testing.T,
	h home.Home,
) *session.Session {
	t.Helper()
	require.NoError(t, os.MkdirAll(h.State(), ownerDirMode))
	sess, err := migration.Begin(context.Background(), h, apply.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })
	require.NoError(t, sess.RunPreOpen(context.Background(), migration.PreOpenImpls()))
	return sess
}
