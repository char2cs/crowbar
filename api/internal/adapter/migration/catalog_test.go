package migration_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func inspect(
	t *testing.T,
	h home.Home,
) migrate.Report {
	t.Helper()
	cat, err := migration.Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, migration.Implemented, migrate.Options{})
	require.NoError(t, err)
	return report
}

func TestCatalog_IsValid(t *testing.T) {
	cat, err := migration.Catalog()

	require.NoError(t, err)
	assert.Equal(t, 2, cat.Known(), "the ledger layout and the layout step are the two bumps")
}

func TestCatalog_TheImportRunsAfterTheStoresOpenAndTheBumpRunsBefore(t *testing.T) {
	h := testutil.FixtureHome(t)

	report := inspect(t, h)

	phases := map[int]migrate.Phase{}
	for _, step := range report.Steps {
		phases[step.Step.Number] = step.Step.Phase
	}
	for _, number := range []int{migration.StepLedgerLayout, migration.StepChatLedger, migration.StepRetireLegacy, migration.StepOwnerOnly, migration.StepLayout} {
		assert.Equal(t, migrate.PreOpen, phases[number], number)
	}
	for _, number := range []int{migration.StepSpaces, migration.StepFolders, migration.StepThreads, migration.StepSplitViewDB, migration.StepThreadData, migration.StepHandOff, migration.StepDrop} {
		assert.Equal(t, migrate.PostOpen, phases[number], number)
	}
}

func TestCatalog_ListsTheImportStepsInOrder(t *testing.T) {
	h := testutil.FixtureHome(t)

	report := inspect(t, h)

	var got []string
	for _, step := range report.Steps {
		got = append(got, step.Step.Name)
	}
	assert.Equal(t, []string{
		"ledger-layout", "chat-ledger", "retire-legacy", "owner-only", "layout",
		"spaces", "folders", "threads", "split-view-db", "thread-data", "hand-off", "drop",
	}, got)
}

func TestCatalog_PlansAreEmptyWithoutALegacyStore(t *testing.T) {
	h := testutil.FixtureHome(t)

	report := inspect(t, h)

	for _, step := range report.Steps {
		assert.True(t, step.Plan.Empty() || step.Step.Number == migration.StepLedgerLayout, step.Step.Name)
	}
	assert.False(t, report.Backup.Required)
}

func TestCatalog_PlansConvertEachStepWhenALegacyStoreExists(t *testing.T) {
	tests := []struct {
		name    string
		number  int
		subject string
		backsUp []string
	}{
		{"spaces", migration.StepSpaces, "projects → spaces", []string{"shell/settings.json", "shell/layout.json", "shell/review-viewed.json", "shell/sidebar.json"}},
		{"folders", migration.StepFolders, "repos and workspaces → owned folders", nil},
		{"threads", migration.StepThreads, "chats → threads and placements", nil},
		{"split view.db", migration.StepSplitViewDB, "state/view.db → one store per owner", nil},
		{"thread data", migration.StepThreadData, "chats/<id> and terminal buffers → threads/<id>", []string{"chats/*/relay", "chats/*/prompt-requests", "projects/*/*/workspaces/*/storages", "projects/*/workspaces/*/storages"}},
		{"hand-off", migration.StepHandOff, "git facts → hand-off records for owner git", nil},
		{"drop", migration.StepDrop, "git-only fields and review tables dropped", nil},
	}
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/view.db", "rows")
	before := testutil.TreeSnapshot(t, h)

	report := inspect(t, h)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i := indexOf(report, tt.number)
			require.GreaterOrEqual(t, i, 0)
			assert.Equal(t, migrate.Plan{
				Actions:       []migrate.Action{{Kind: migrate.Convert, Subject: tt.subject, Count: migrate.Unknown}},
				RewritesState: true,
				BacksUp:       tt.backsUp,
			}, report.Steps[i].Plan)
		})
	}
	assert.True(t, report.Backup.Required)
	assert.Equal(t, before, testutil.TreeSnapshot(t, h), "a plan writes nothing")
}

func TestCatalog_ALegacyStoreThatCannotBeExaminedFailsThePlan(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state", "")
	cat, err := migration.Catalog()
	require.NoError(t, err)

	_, err = migrate.Inspect(context.Background(), h, cat, migration.Implemented, migrate.Options{})

	require.Error(t, err)
}

func indexOf(
	report migrate.Report,
	number int,
) int {
	for i, step := range report.Steps {
		if step.Step.Number == number {
			return i
		}
	}
	return -1
}
