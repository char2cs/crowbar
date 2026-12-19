package flow_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/require"

	flow "github.com/char2cs/crowbar/api/tests/flows"
	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/variant/choice"
	"github.com/char2cs/crowbar/api/tests/flows/variant/refuse"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
)

const (
	apiDir        = "../.."
	v0Dir         = "binding/v0"
	v0PathPrefix  = "/v0/"
	buildDeadline = 10 * time.Minute
	extensionRow  = `  - id: UF-EXT-01
    area: EXT
    destination: "shell"
`
)

func baselineSuite() fstest.MapFS {
	files := suite("holds: []\n", twoFlowFiles())
	files["flows.yaml"] = &fstest.MapFile{Data: []byte(twoFlows + extensionRow)}
	files["scenarios/EXT/UF-EXT-01.yaml"] = &fstest.MapFile{Data: []byte(scenarioFile("UF-EXT-01", "[api, cli]", "[]"))}
	return files
}

func reportedAsNotApplicable(
	t *testing.T,
	outcomes []verdict.Outcome,
) (
	reported []string,
) {
	t.Helper()
	for _, outcome := range outcomes {
		require.Equal(t, verdict.StatusSkipped, outcome.Status)
		require.ErrorIs(t, outcome.Err, verdict.ErrSkipped)
		require.ErrorIs(t, outcome.Err, flow.ErrNotInBaseline)
		reported = append(reported, string(outcome.Job.Case.ID)+" "+outcome.Job.Case.Name())
	}
	return reported
}

func TestBaselineSelectsV0(t *testing.T) {
	for _, requested := range []string{"", "v0", "v1"} {
		t.Run("requested "+requested, func(t *testing.T) {
			chosen := flow.Baseline(settings(t, map[string]string{choice.EnvAPI: requested}))
			require.Equal(t, daemon.V0, chosen.Version)
		})
	}
}

func TestPlanBaseline(t *testing.T) {
	steady := []string{"UF-SPC-01 api/steady", "UF-SPC-01 cli/steady", "UF-SPC-01 shell/steady", "UF-THR-03 api/steady"}
	tests := []struct {
		name         string
		files        fstest.MapFS
		wantJobs     []string
		wantNotApply []string
	}{
		{
			name:     "flows with no new surface all run",
			files:    suite("holds: []\n", twoFlowFiles()),
			wantJobs: steady,
		},
		{
			name:         "extension flows are reported n/a, never dropped silently",
			files:        baselineSuite(),
			wantJobs:     steady,
			wantNotApply: []string{"UF-EXT-01 api/steady", "UF-EXT-01 cli/steady"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			jobs, notApplicable, err := flow.PlanBaseline(tc.files, time.Now(), settings(t, nil))
			require.NoError(t, err)
			require.Equal(t, tc.wantJobs, ids(jobs))
			require.Equal(t, tc.wantNotApply, reportedAsNotApplicable(t, notApplicable))
		})
	}
}

func TestPlanBaselineGate(t *testing.T) {
	_, _, err := flow.PlanBaseline(fstest.MapFS{}, time.Now(), settings(t, nil))
	require.ErrorIs(t, err, os.ErrNotExist)
}

func TestBaselineBindingSpeaksV0(t *testing.T) {
	tables, err := binding.Load(os.DirFS("binding"))
	require.NoError(t, err)
	tests := []struct {
		name   string
		action string
		args   map[string]any
		method string
		path   string
	}{
		{name: "pairing", action: refuse.ActionPairRedeem, args: map[string]any{"code": "abc"}, method: "POST", path: "/v0/pair"},
		{name: "stream", action: refuse.ActionStreamOpen, method: "GET", path: "/v0/stream"},
		{name: "health", action: "health.get", method: "GET", path: "/v0/health"},
		{
			name:   "thread under a repo",
			action: "thread.prompt",
			args:   map[string]any{"projectId": "p", "repoId": "r", "id": "t"},
			method: "POST",
			path:   "/v0/projects/p/repos/r/chats/t/prompts",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			request, resolveErr := tables.Resolve(daemon.V0, tc.action, tc.args)
			require.NoError(t, resolveErr)
			require.Equal(t, tc.method, request.Method)
			require.Equal(t, tc.path, request.Path)
		})
	}
	for _, action := range []string{refuse.ActionExtensionDisable, refuse.ActionExtensionEnable, refuse.ActionExtensionCrash} {
		_, resolveErr := tables.Resolve(daemon.V0, action, nil)
		require.ErrorIs(t, resolveErr, binding.ErrUnknownAction, action)
	}
}

func TestBaselineTablesStayOnV0(t *testing.T) {
	entries, err := os.ReadDir(v0Dir)
	require.NoError(t, err)
	require.NotEmpty(t, entries)
	for _, entry := range entries {
		source, readErr := os.ReadFile(filepath.Join(v0Dir, entry.Name()))
		require.NoError(t, readErr)
		table, parseErr := binding.ParseTable(source)
		require.NoError(t, parseErr, entry.Name())
		for action, route := range table {
			require.True(t, strings.HasPrefix(route.Path, v0PathPrefix), "%s: %s", entry.Name(), action)
		}
	}
}

func TestBaseline(t *testing.T) {
	if os.Getenv(flow.EnvBaseline) == "" {
		t.Skipf("set %s to run the develop baseline recipe", flow.EnvBaseline)
	}
	ctx, cancel := context.WithTimeout(context.Background(), buildDeadline)
	defer cancel()
	binary, err := daemon.Builder{APIDir: apiDir, OutDir: t.TempDir()}.Build(ctx)
	require.NoError(t, err)
	config, err := choice.SettingsFromEnv(os.Getenv)
	require.NoError(t, err)
	config = flow.Baseline(config)
	jobs, notApplicable, err := flow.PlanBaseline(os.DirFS("."), time.Now(), config)
	require.NoError(t, err)
	for _, outcome := range runLive(t, binary, config, jobs, notApplicable) {
		t.Errorf("%s %s: %v", outcome.Job.Case.ID, outcome.Job.Case.Name(), outcome.Err)
	}
}
