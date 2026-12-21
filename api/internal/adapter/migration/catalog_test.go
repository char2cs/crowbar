package migration

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/split"
	steppkg "github.com/char2cs/crowbar/api/internal/adapter/migration/internal/step"
	"github.com/char2cs/crowbar/api/internal/core/home"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/core/migrate/change"
	migratereport "github.com/char2cs/crowbar/api/internal/core/migrate/report"
	"github.com/char2cs/crowbar/api/internal/core/migrate/setting"
	migratestep "github.com/char2cs/crowbar/api/internal/core/migrate/step"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func inspect(
	t *testing.T,
	h home.Home,
) migratereport.Report {
	t.Helper()
	cat, err := Catalog()
	require.NoError(t, err)
	report, err := migrate.Inspect(context.Background(), h, cat, Implemented, setting.Options{})
	require.NoError(t, err)
	return report
}

func TestCatalog_IsValid(t *testing.T) {
	cat, err := Catalog()

	require.NoError(t, err)
	assert.Equal(t, 2, cat.Known(), "the ledger layout and the layout step are the two bumps")
}

func TestCatalog_TheImportRunsAfterTheStoresOpenAndTheBumpRunsBefore(t *testing.T) {
	h := testutil.FixtureHome(t)

	report := inspect(t, h)

	phases := map[int]migratestep.Phase{}
	for _, step := range report.Steps {
		phases[step.Step.Number] = step.Step.Phase
	}
	for _, number := range []int{steppkg.LedgerLayout, steppkg.ChatLedger, steppkg.RetireLegacy, steppkg.OwnerOnly, steppkg.Layout} {
		assert.Equal(t, migratestep.PreOpen, phases[number], number)
	}
	for _, number := range []int{steppkg.Spaces, steppkg.Folders, steppkg.Threads, steppkg.SplitViewDB, steppkg.ThreadData, steppkg.HandOff, steppkg.Drop} {
		assert.Equal(t, migratestep.PostOpen, phases[number], number)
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
		assert.True(t, step.Plan.Empty() || step.Step.Number == steppkg.LedgerLayout, step.Step.Name)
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
		{"spaces", steppkg.Spaces, "projects → spaces", []string{"shell/settings.json", "shell/layout.json", "shell/review-viewed.json", "shell/sidebar.json"}},
		{"folders", steppkg.Folders, "repos and workspaces → owned folders", nil},
		{"threads", steppkg.Threads, "chats → threads and placements", nil},
		{"split view.db", steppkg.SplitViewDB, split.Subject, nil},
		{"thread data", steppkg.ThreadData, "chats/<id> and terminal buffers → threads/<id>", []string{"chats/*/relay", "chats/*/prompt-requests", "projects/*/*/workspaces/*/storages", "projects/*/workspaces/*/storages"}},
		{"hand-off", steppkg.HandOff, "git facts → hand-off records for owner git", nil},
		{"drop", steppkg.Drop, "git-only fields and review tables dropped", nil},
	}
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "state/view.db", "rows")
	before := testutil.TreeSnapshot(t, h)

	report := inspect(t, h)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i := indexOf(report, tt.number)
			require.GreaterOrEqual(t, i, 0)
			assert.Equal(t, change.Plan{
				Actions:       []change.Action{{Kind: change.Convert, Subject: tt.subject, Count: change.Unknown}},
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
	cat, err := Catalog()
	require.NoError(t, err)

	_, err = migrate.Inspect(context.Background(), h, cat, Implemented, setting.Options{})

	require.Error(t, err)
}

func indexOf(
	report migratereport.Report,
	number int,
) int {
	for i, step := range report.Steps {
		if step.Step.Number == number {
			return i
		}
	}
	return -1
}
