package boot

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/bootgate"
	migratesession "github.com/char2cs/crowbar/api/internal/core/migrate/session"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"

	"github.com/char2cs/crowbar/api/internal/testutil"
)

func current(
	session *migratesession.Session,
) bootgate.Report {
	report := &Report{}
	report.Publish(session)
	return report.Current()
}

func TestReport_IsStartingUntilAStepStarts(t *testing.T) {
	sess, err := migration.Begin(t.Context(), testutil.FixtureHome(t), setting.Options{})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })

	assert.Equal(t, bootgate.Report{State: bootgate.StateMigrating, Message: StartingMessage}, current(sess))
}
