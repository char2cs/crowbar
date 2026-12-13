package migration_test

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestImplemented_CoversEveryCatalogStep(t *testing.T) {
	tests := []struct {
		name   string
		number int
		want   bool
	}{
		{"ledger layout", migration.StepLedgerLayout, true},
		{"chat ledger", migration.StepChatLedger, true},
		{"retire legacy", migration.StepRetireLegacy, true},
		{"owner only", migration.StepOwnerOnly, true},
		{"layout", migration.StepLayout, true},
		{"spaces", migration.StepSpaces, true},
		{"folders", migration.StepFolders, true},
		{"threads", migration.StepThreads, true},
		{"split view.db", migration.StepSplitViewDB, true},
		{"thread data", migration.StepThreadData, true},
		{"hand-off", migration.StepHandOff, true},
		{"drop", migration.StepDrop, true},
		{"an unknown step", 99, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, migration.Implemented(tt.number))
		})
	}
}

func TestBegin_AHomeWithoutLegacyDataMigratesToTheCurrentLayout(t *testing.T) {
	h := testutil.FixtureHome(t)
	sess, err := migration.Begin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })

	require.NoError(t, migration.RunAll(context.Background(), sess, migration.Impls(migration.ImplArgs{})))

	layout, err := os.ReadFile(h.LayoutFile())
	require.NoError(t, err)
	assert.Equal(t, "2\n", string(layout))
}

func TestBegin_ARefusedHomeIsALiveHaltedSession(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "LAYOUT", "9\n")
	sess, err := migration.Begin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })

	require.NotNil(t, sess.Halt())
	assert.Equal(t, migrate.HaltLayoutNewer, sess.Halt().Reason)
	var halt *migrate.Halt
	require.ErrorAs(t, sess.RunPreOpen(context.Background(), migration.PreOpenImpls()), &halt)
	assert.NoDirExists(t, h.MigrateDir())
}

func TestBegin_TheImportRunsAfterTheLayoutBumpWithTheStoresOpen(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/view.db", "rows")
	sess, err := migration.Begin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })

	require.NoError(t, sess.RunPreOpen(context.Background(), migration.PreOpenImpls()))

	layout, err := os.ReadFile(h.LayoutFile())
	require.NoError(t, err)
	assert.Equal(t, "2\n", string(layout))
	var halt *migrate.Halt
	require.ErrorAs(t, sess.RunPostOpen(context.Background(), migration.PreOpenImpls()), &halt)
	assert.Contains(t, halt.Message, `migration step 14 "spaces" cannot run`)
}
