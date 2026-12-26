package retirelegacy_test

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/owneronly"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/retirelegacy"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/splitviewdb"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/catalog"
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/chatledger"
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/chatdb"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	migrateapply "github.com/char2cs/crowbar/api/internal/core/migrate/apply"
	"github.com/char2cs/crowbar/api/internal/core/migrate/halt"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/testutil"
	"github.com/char2cs/crowbar/api/internal/testutil/migratetest"
)

const (
	legacyActivityDB = "agent_activity.db"
	legacyRunnerDB   = "agent_runner.db"
)

type legacyPrompt struct {
	RequestID  string    `json:"requestId"`
	Text       string    `json:"text"`
	State      string    `json:"state"`
	ProviderID string    `json:"providerId"`
	CreatedAt  time.Time `json:"createdAt"`
	UpdatedAt  time.Time `json:"updatedAt"`
}

func legacyPaths() []string {
	return []string{
		"state/store/" + legacyActivityDB,
		"state/store/" + legacyRunnerDB,
		"state/events/node.db",
		"state/events/agent_activity_snapshots.db",
		"state/upgrades/chat-types-done-long-ago",
		"chats/c1/" + chatdb.PromptsDir + "/req-1.json",
		"bin/crowbar",
	}
}

func legacyHome(
	t *testing.T,
) home.Home {
	t.Helper()
	h := testutil.FixtureHome(t)
	prompt, err := json.Marshal(legacyPrompt{
		RequestID: "req-1", Text: "hello", State: "accepted", ProviderID: "p",
		CreatedAt: time.Date(2026, 10, 1, 9, 0, 0, 0, time.UTC), UpdatedAt: time.Date(2026, 10, 1, 9, 0, 1, 0, time.UTC),
	})
	require.NoError(t, err)
	for _, rel := range legacyPaths() {
		testutil.WriteFile(t, h, rel, "legacy bytes of "+filepath.Base(rel))
	}
	testutil.WriteFile(t, h, "state/store/"+legacyActivityDB, "")
	testutil.WriteFile(t, h, "state/store/"+legacyRunnerDB, "")
	testutil.WriteFile(t, h, "chats/c1/"+chatdb.PromptsDir+"/req-1.json", string(prompt))
	return h
}

func bootLedgerSteps(
	t *testing.T,
	h home.Home,
) {
	t.Helper()
	keep := []int{catalog.ChatLedger, catalog.LedgerLayout, catalog.RetireLegacy}
	steps := slices.DeleteFunc(catalog.Steps(chatledger.Plan, retirelegacy.Plan(retireLedger()), owneronly.Plan, splitviewdb.Plan), func(s migratestep.Step) bool { return !slices.Contains(keep, s.Number) })
	cat, err := migrate.NewCatalog(steps...)
	require.NoError(t, err)
	impls := migrateapply.Routines{}
	for _, n := range keep {
		impls[n] = migration.PreOpenImpls()[n]
	}
	sess, err := migrate.Begin(context.Background(), h, cat, migrateapply.Options{Version: "v-test"})
	require.NoError(t, err)
	require.NoError(t, sess.RunPreOpen(context.Background(), impls))
	require.NoError(t, sess.RunPostOpen(context.Background(), impls))
	require.NoError(t, sess.Close())
}

func exists(
	h home.Home,
	rel string,
) bool {
	_, err := os.Lstat(filepath.Join(h.Root(), filepath.FromSlash(rel)))
	return err == nil
}

func TestRetireLegacy_DeletesTheLegacyFilesOnTheBootAfterTheMigratedHomeBooted(t *testing.T) {
	h := legacyHome(t)

	bootLedgerSteps(t, h)

	for _, rel := range legacyPaths() {
		assert.True(t, exists(h, rel), "the migrating boot deletes nothing: %s", rel)
	}
	layout, err := os.ReadFile(h.LayoutFile())
	require.NoError(t, err)
	assert.Equal(t, "1\n", string(layout), "a migrated home says its layout")

	bootLedgerSteps(t, h)

	for _, rel := range legacyPaths() {
		assert.False(t, exists(h, rel), "the boot after deletes %s", rel)
	}
	for _, dir := range []string{"chats", "state/upgrades", "bin"} {
		assert.False(t, exists(h, dir), "an emptied legacy directory goes too: %s", dir)
	}
	assert.True(t, exists(h, "state/store/chat_ledger.db"))
	retired := migratetest.Applied(t, h)[catalog.RetireLegacy]
	require.Len(t, retired, 2)
	assert.Equal(t, int64(len(legacyPaths())), retired[1]["deleted_files"])

	before := len(migratetest.Applied(t, h)[catalog.RetireLegacy])
	bootLedgerSteps(t, h)
	assert.Len(t, migratetest.Applied(t, h)[catalog.RetireLegacy], before, "with nothing left the step does not run again")
}

func TestRetireLegacy_KeepsAFileTheBackupDoesNotHoldAsItIs(t *testing.T) {
	h := legacyHome(t)
	bootLedgerSteps(t, h)
	testutil.WriteFile(t, h, "state/events/node.db", "written by an older build after the upgrade")

	bootLedgerSteps(t, h)

	assert.True(t, exists(h, "state/events/node.db"))
	assert.False(t, exists(h, "state/store/"+legacyActivityDB))
	retired := migratetest.Applied(t, h)[catalog.RetireLegacy]
	assert.Equal(t, int64(1), retired[len(retired)-1]["kept_files"])
	assert.Contains(t, migratetest.Notes(t, h)[catalog.RetireLegacy], "state/events/node.db")

	bootLedgerSteps(t, h)
	assert.Len(t, migratetest.Applied(t, h)[catalog.RetireLegacy], len(retired), "an unchanged kept file is not hashed again")
}

func TestLedgerLayout_ABuildThatKnowsOnlyLayoutZeroHaltsOnAMigratedHome(t *testing.T) {
	h := legacyHome(t)
	bootLedgerSteps(t, h)
	older, err := migrate.NewCatalog(migratestep.Step{Number: catalog.ChatLedger, Name: "chat-ledger", Phase: migratestep.PreOpen, Plan: chatledger.Plan, Recurs: true})
	require.NoError(t, err)
	before := testutil.TreeSnapshot(t, h)

	sess, err := migrate.Begin(context.Background(), h, older, migrateapply.Options{Version: "older"})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })

	require.NotNil(t, sess.Halt())
	assert.Equal(t, halt.LayoutNewer, sess.Halt().Reason)
	assert.Contains(t, sess.Halt().Message, "run a newer Crowbar")
	assert.Equal(t, before, testutil.TreeSnapshot(t, h))
}

func retireLedger() retirelegacy.Ledger {
	return retirelegacy.Ledger{
		Step:    migratestep.ID{Number: catalog.ChatLedger, Name: catalog.ChatLedgerName},
		Layout:  catalog.LegacyLayout,
		Settled: chatledger.Settled,
	}
}
