package migration

import (
	"context"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestImplemented_CoversEveryCatalogStep(t *testing.T) {
	tests := []struct {
		name   string
		number int
		want   bool
	}{
		{"ledger layout", StepLedgerLayout, true},
		{"chat ledger", StepChatLedger, true},
		{"retire legacy", StepRetireLegacy, true},
		{"owner only", StepOwnerOnly, true},
		{"layout", StepLayout, true},
		{"spaces", StepSpaces, true},
		{"folders", StepFolders, true},
		{"threads", StepThreads, true},
		{"split view.db", StepSplitViewDB, true},
		{"thread data", StepThreadData, true},
		{"hand-off", StepHandOff, true},
		{"drop", StepDrop, true},
		{"an unknown step", 99, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Implemented(tt.number))
		})
	}
}

func TestBegin_AHomeWithoutLegacyDataMigratesToTheCurrentLayout(t *testing.T) {
	h := testutil.FixtureHome(t)
	sess, err := Begin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })

	require.NoError(t, RunAll(context.Background(), sess, Impls(ImplArgs{})))

	layout, err := os.ReadFile(h.LayoutFile())
	require.NoError(t, err)
	assert.Equal(t, "2\n", string(layout))
}

func TestBegin_ARefusedHomeIsALiveHaltedSession(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "LAYOUT", "9\n")
	sess, err := Begin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })

	require.NotNil(t, sess.Halt())
	assert.Equal(t, migrate.HaltLayoutNewer, sess.Halt().Reason)
	var halt *migrate.Halt
	require.ErrorAs(t, sess.RunPreOpen(context.Background(), PreOpenImpls()), &halt)
	assert.NoDirExists(t, h.MigrateDir())
}

func TestBegin_TheImportRunsAfterTheLayoutBumpWithTheStoresOpen(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/view.db", "rows")
	sess, err := Begin(context.Background(), h, migrate.Options{Version: "v-test"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })

	require.NoError(t, sess.RunPreOpen(context.Background(), PreOpenImpls()))

	layout, err := os.ReadFile(h.LayoutFile())
	require.NoError(t, err)
	assert.Equal(t, "2\n", string(layout))
	var halt *migrate.Halt
	require.ErrorAs(t, sess.RunPostOpen(context.Background(), PreOpenImpls()), &halt)
	assert.Contains(t, halt.Message, `migration step 14 "spaces" cannot run`)
}
