package internal_test

import (
	"log/slog"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal"
	"github.com/char2cs/crowbar/api/internal/adapter/migration"
	"github.com/char2cs/crowbar/api/internal/core/bootgate"
	"github.com/char2cs/crowbar/api/internal/core/migrate"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/option"
	"github.com/char2cs/crowbar/api/internal/testutil"
)

func TestReport_IsStartingUntilTheSessionIsPublished(t *testing.T) {
	h := testutil.FixtureHome(t)
	testutil.WriteFile(t, h, "LAYOUT", "9\n")
	sock := testutil.ShortSocket(t)
	client := testutil.UnixClient(t, sock)
	var health, refusal answer
	askBeforePublish := slog.New(testutil.OnLog("migrate: halted", func(slog.Record) {
		health = call(t, client, http.MethodGet, "/v1/health", nil)
		refusal = call(t, client, http.MethodGet, "/v1/spaces", nil)
	}))

	c, err := internal.New(t.Context(), "unix://"+sock, nil,
		option.WithHomeDir(h.Root()), withMigrateLog(askBeforePublish))
	require.NoError(t, err)
	t.Cleanup(c.Close)

	assert.Equal(t, http.StatusOK, health.status)
	assert.Equal(t, "migrating", health.Data.Status, health.raw)
	assert.Equal(t, "null", string(health.Data.Detail), health.raw)
	assert.Equal(t, http.StatusServiceUnavailable, refusal.status)
	assert.Equal(t, "daemon_migrating", refusal.Code)
	assert.Equal(t, "Crowbar is starting", refusal.Error)
}

type progress struct {
	Phase string     `json:"phase"`
	Step  migrate.ID `json:"step"`
	Index int        `json:"index"`
	Total int        `json:"total"`
}

func TestReport_NamesTheStepThatIsRunning(t *testing.T) {
	h := testutil.FixtureHome(t)
	sock := testutil.ShortSocket(t)
	client := testutil.UnixClient(t, sock)
	var healths, refusals []answer
	askAtEachStep := slog.New(testutil.OnLog("migrate: step started", func(slog.Record) {
		healths = append(healths, call(t, client, http.MethodGet, "/v1/health", nil))
		refusals = append(refusals, call(t, client, http.MethodGet, "/v1/spaces", nil))
	}))

	c, err := internal.New(t.Context(), "unix://"+sock, nil,
		option.WithHomeDir(h.Root()), withMigrateLog(askAtEachStep))
	require.NoError(t, err)
	t.Cleanup(c.Close)

	require.Len(t, healths, 12)
	for _, health := range healths {
		assert.Equal(t, http.StatusOK, health.status)
		assert.Equal(t, "migrating", health.Data.Status, health.raw)
	}
	assert.Equal(t, progress{Phase: "pre-open", Step: migrate.ID{Number: 9, Name: "ledger-layout"}, Index: 1, Total: 12},
		detail[progress](t, healths[0]))
	assert.Equal(t, progress{Phase: "pre-open", Step: migrate.ID{Number: 6, Name: "chat-ledger"}, Index: 2, Total: 12},
		detail[progress](t, healths[1]))
	assert.Equal(t, http.StatusServiceUnavailable, refusals[0].status)
	assert.Equal(t, "daemon_migrating", refusals[0].Code)
	assert.Equal(t, "Crowbar is upgrading its data (step 1 of 12: ledger-layout)", refusals[0].Error)
	assert.Equal(t, "Crowbar is upgrading its data (step 2 of 12: chat-ledger)", refusals[1].Error)
	assert.Equal(t, "Crowbar is upgrading its data (step 12 of 12: drop)", refusals[11].Error)
}

func TestBootReport_RefusalCodesAreProblemCodes(t *testing.T) {
	assert.Equal(t, "daemon_"+string(bootgate.StateMigrating), string(problem.DaemonMigrating))
	assert.Equal(t, "daemon_"+string(bootgate.StateHalted), string(problem.DaemonHalted))
	assert.Equal(t, http.StatusServiceUnavailable, problem.DaemonMigrating.Status())
}

func TestBootReport_IsStartingUntilAStepStarts(t *testing.T) {
	sess, err := migration.Begin(t.Context(), testutil.FixtureHome(t), migrate.Options{})
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close()) })

	assert.Equal(t, bootgate.Report{State: bootgate.StateMigrating, Message: internal.StartingMessage}, internal.ReportOf(sess))
}
