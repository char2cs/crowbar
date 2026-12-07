package flow_test

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/require"

	flow "github.com/char2cs/crowbar/api/tests/flows"
	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/fault"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
)

const (
	apiDir       = "../.."
	v0Dir        = "binding/v0"
	v0PathPrefix = "/v0/"
	extensionRow = `  - id: UF-EXT-01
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
	outcomes []variant.Outcome,
) (
	reported []string,
) {
	t.Helper()
	for _, outcome := range outcomes {
		require.Equal(t, variant.StatusSkipped, outcome.Status)
		require.ErrorIs(t, outcome.Err, variant.ErrSkipped)
		require.ErrorIs(t, outcome.Err, flow.ErrNotInBaseline)
		reported = append(reported, string(outcome.Job.Case.ID)+" "+outcome.Job.Case.Name())
	}
	return reported
}

func TestBaselineSelectsV0(t *testing.T) {
	for _, requested := range []string{"", "v0", "v1"} {
		t.Run("requested "+requested, func(t *testing.T) {
			chosen := flow.Baseline(settings(t, map[string]string{variant.EnvAPI: requested}))
			require.Equal(t, engine.V0, chosen.Version)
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
		{name: "pairing", action: variant.ActionPairRedeem, args: map[string]any{"code": "abc"}, method: "POST", path: "/v0/pair"},
		{name: "stream", action: variant.ActionStreamOpen, method: "GET", path: "/v0/stream"},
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
			request, resolveErr := tables.Resolve(engine.V0, tc.action, tc.args)
			require.NoError(t, resolveErr)
			require.Equal(t, tc.method, request.Method)
			require.Equal(t, tc.path, request.Path)
		})
	}
	for _, action := range []string{variant.ActionExtensionDisable, variant.ActionExtensionEnable, variant.ActionExtensionCrash} {
		_, resolveErr := tables.Resolve(engine.V0, action, nil)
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
	ctx, cancel := context.WithTimeout(context.Background(), runDeadline)
	defer cancel()
	binary, err := engine.Builder{APIDir: apiDir, OutDir: t.TempDir()}.Build(ctx)
	require.NoError(t, err)
	config, err := variant.SettingsFromEnv(os.Getenv)
	require.NoError(t, err)
	config = flow.Baseline(config)
	jobs, notApplicable, err := flow.PlanBaseline(os.DirFS("."), time.Now(), config)
	require.NoError(t, err)
	fixtures, err := filepath.Abs("fixtures")
	require.NoError(t, err)
	tables, err := binding.Load(os.DirFS("binding"))
	require.NoError(t, err)
	artifacts := config.Artifacts
	if artifacts == "" {
		artifacts = t.TempDir()
	}
	live := variant.NewLive(variant.Config{
		Binary:    binary,
		Version:   config.Version,
		Timeouts:  engine.DefaultTimeouts(),
		Scratch:   t.TempDir(),
		Fixtures:  fixtures,
		Artifacts: engine.Artifacts{Dir: artifacts},
		Resolver:  tables,
		Start:     fault.StartProcess,
		DiskFull:  variant.NewTmpfsMounter(diskFullBytes, fault.RunMount, fault.RunUnmount),
		SlowFS:    variant.NewSlowMounter(fault.Delay(slowFSDelay)),
		Launch:    variant.Unavailable,
	})
	outcomes := variant.NewRunner(config.Workers, variant.NewPlayer(config.Version, live)).Run(ctx, jobs)
	platform, err := variant.PlatformOf(runtime.GOOS)
	require.NoError(t, err)
	failed, err := conclude(t, config.JUnit, platform, append(outcomes, notApplicable...))
	require.NoError(t, err)
	for _, outcome := range failed {
		t.Errorf("%s %s: %v", outcome.Job.Case.ID, outcome.Job.Case.Name(), outcome.Err)
	}
}
