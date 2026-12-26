package flow_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/build"
	"github.com/char2cs/crowbar/api/tests/extkit/session/command"
	flow "github.com/char2cs/crowbar/api/tests/flows"
	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
	"github.com/char2cs/crowbar/api/tests/flows/engine/daemon"
	"github.com/char2cs/crowbar/api/tests/flows/engine/stage"
	"github.com/char2cs/crowbar/api/tests/flows/fault/boot"
	"github.com/char2cs/crowbar/api/tests/flows/fault/mount"
	"github.com/char2cs/crowbar/api/tests/flows/fault/slow"
	"github.com/char2cs/crowbar/api/tests/flows/registry"
	"github.com/char2cs/crowbar/api/tests/flows/registry/entry"
	"github.com/char2cs/crowbar/api/tests/flows/registry/junit"
	"github.com/char2cs/crowbar/api/tests/flows/registry/result"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/arrange"
	"github.com/char2cs/crowbar/api/tests/flows/shell"
	"github.com/char2cs/crowbar/api/tests/flows/variant"
	"github.com/char2cs/crowbar/api/tests/flows/variant/bundled"
	"github.com/char2cs/crowbar/api/tests/flows/variant/choice"
	"github.com/char2cs/crowbar/api/tests/flows/variant/live"
	"github.com/char2cs/crowbar/api/tests/flows/variant/matrix"
	"github.com/char2cs/crowbar/api/tests/flows/variant/play"
	"github.com/char2cs/crowbar/api/tests/flows/variant/verdict"
	"github.com/char2cs/crowbar/api/tests/flows/variant/volume"
)

const (
	scenariosDir  = "scenarios"
	diskFullBytes = 128 << 20
	slowFSDelay   = 50 * time.Millisecond
)

var errBoom = errors.New("boom")

func scenarioFile(
	id string,
	surfaces string,
	variants string,
) string {
	return fmt.Sprintf(`id: %s
surfaces: %s
variants: %s
given:
  - space: main
when:
  - post: {action: thread.send}
then:
  - file: {path: README.md}
`, id, surfaces, variants)
}

func suite(
	quarantineBody string,
	scenarios map[string]string,
) (
	files fstest.MapFS,
) {
	files = fstest.MapFS{
		"flows.yaml":      {Data: []byte(twoFlows)},
		"quarantine.yaml": {Data: []byte(quarantineBody)},
	}
	for name, body := range scenarios {
		files["scenarios/"+name] = &fstest.MapFile{Data: []byte(body)}
	}
	return files
}

const twoFlows = `flows:
  - id: UF-SPC-01
    area: SPC
    destination: "Engine"
  - id: UF-THR-03
    area: THR
    destination: "Engine"
  - id: UF-THR-99
    area: THR
    destination: retired
    retired: folded into THR-03
`

func twoFlowFiles() map[string]string {
	return map[string]string{
		"SPC/UF-SPC-01.yaml": scenarioFile("UF-SPC-01", "[api, cli, shell]", "[shell-restart]"),
		"THR/UF-THR-03.yaml": scenarioFile("UF-THR-03", "[api]", "[engine-kill9-step-1, provider-hang]"),
	}
}

func ids(
	jobs []verdict.Job,
) (
	listed []string,
) {
	for _, job := range jobs {
		listed = append(listed, string(job.Case.ID)+" "+job.Case.Name())
	}
	return listed
}

func settings(
	t *testing.T,
	env map[string]string,
) choice.Settings {
	t.Helper()
	parsed, err := choice.SettingsFromEnv(func(name string) string { return env[name] })
	require.NoError(t, err)
	return parsed
}

func TestPlanByMode(t *testing.T) {
	files := suite("holds: []\n", twoFlowFiles())
	tests := []struct {
		name string
		env  map[string]string
		want []string
	}{
		{
			name: "pull request runs steady api and cli plus the shell smoke set",
			want: []string{"UF-SPC-01 api/steady", "UF-SPC-01 cli/steady", "UF-SPC-01 shell/steady", "UF-THR-03 api/steady"},
		},
		{
			name: "nightly runs every variant on every surface",
			env:  map[string]string{choice.EnvMode: "nightly"},
			want: []string{
				"UF-SPC-01 api/steady", "UF-SPC-01 cli/steady", "UF-SPC-01 shell/steady", "UF-SPC-01 shell/shell-restart",
				"UF-THR-03 api/steady", "UF-THR-03 api/engine-kill9-step-1", "UF-THR-03 api/provider-hang",
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			jobs, _, err := flow.Plan(files, time.Now(), settings(t, tc.env))
			require.NoError(t, err)
			require.Equal(t, tc.want, ids(jobs))
		})
	}
}

func TestPlanReportsACaseWithoutACheckOnItsSurface(t *testing.T) {
	files := twoFlowFiles()
	files["SPC/UF-SPC-01.yaml"] = strings.Replace(
		scenarioFile("UF-SPC-01", "[api, shell]", "[]"), "file: {path: README.md}", "shell: {id: screen, text: done}", 1,
	)

	jobs, unchecked, err := flow.Plan(suite("holds: []\n", files), time.Now(), settings(t, map[string]string{choice.EnvRepeat: "2"}))

	require.NoError(t, err)
	require.Equal(t, []string{
		"UF-SPC-01 shell/steady", "UF-THR-03 api/steady",
		"UF-SPC-01 shell/steady", "UF-THR-03 api/steady",
	}, ids(jobs))
	require.Len(t, unchecked, 1)
	require.Equal(t, "api/steady", unchecked[0].Job.Case.Name())
	require.Equal(t, verdict.StatusSkipped, unchecked[0].Status)
	require.ErrorIs(t, unchecked[0].Err, flow.ErrNoCheck)
	require.ErrorContains(t, unchecked[0].Err, "no check on this surface")
}

func TestPlanShardsPartitionTheSuite(t *testing.T) {
	files := suite("holds: []\n", twoFlowFiles())
	whole, _, err := flow.Plan(files, time.Now(), settings(t, map[string]string{choice.EnvMode: "nightly"}))
	require.NoError(t, err)
	var union []string
	for _, shard := range []string{"1/3", "2/3", "3/3"} {
		jobs, _, planErr := flow.Plan(files, time.Now(), settings(t, map[string]string{choice.EnvMode: "nightly", choice.EnvShard: shard}))
		require.NoError(t, planErr)
		union = append(union, ids(jobs)...)
	}
	require.ElementsMatch(t, ids(whole), union)
}

func TestPlanRepeatRunsTheWholeSelectionEachRound(t *testing.T) {
	files := suite("holds: []\n", twoFlowFiles())
	once, _, err := flow.Plan(files, time.Now(), settings(t, nil))
	require.NoError(t, err)
	jobs, _, err := flow.Plan(files, time.Now(), settings(t, map[string]string{choice.EnvRepeat: "20"}))
	require.NoError(t, err)
	require.Len(t, jobs, 20*len(once))
	require.Equal(t, 1, jobs[0].Repetition)
	require.Equal(t, 20, jobs[len(jobs)-1].Repetition)
}

func TestPlanSelection(t *testing.T) {
	files := suite("holds: []\n", twoFlowFiles())
	files["scenarios/THR/UF-THR-03.yaml"] = &fstest.MapFile{Data: []byte(strings.Replace(
		scenarioFile("UF-THR-03", "[api]", "[]"), "surfaces:", "tags: [\"@real\"]\nsurfaces:", 1,
	))}
	tests := []struct {
		name string
		env  map[string]string
		want []string
	}{
		{name: "by id", env: map[string]string{choice.EnvIDs: "UF-SPC-01"}, want: []string{"UF-SPC-01 api/steady", "UF-SPC-01 cli/steady", "UF-SPC-01 shell/steady"}},
		{name: "by tag", env: map[string]string{choice.EnvTags: "@real"}, want: []string{"UF-THR-03 api/steady"}},
		{name: "by id and tag", env: map[string]string{choice.EnvIDs: "UF-SPC-01", choice.EnvTags: "@real"}},
		{name: "smoke set is a setting", env: map[string]string{choice.EnvSmoke: "UF-THR-03"}, want: []string{"UF-SPC-01 api/steady", "UF-SPC-01 cli/steady", "UF-THR-03 api/steady"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			jobs, _, err := flow.Plan(files, time.Now(), settings(t, tc.env))
			require.NoError(t, err)
			require.Equal(t, tc.want, ids(jobs))
		})
	}
}

func TestPlanSelectionToleratesIDsWithoutScenario(t *testing.T) {
	files := suite("holds: []\n", map[string]string{"SPC/UF-SPC-01.yaml": twoFlowFiles()["SPC/UF-SPC-01.yaml"]})
	tests := []struct {
		name    string
		env     map[string]string
		want    []string
		wantErr error
	}{
		{name: "the full suite refuses a gap", wantErr: registry.ErrMissingScenario},
		{name: "a selection plans what exists", env: map[string]string{choice.EnvIDs: "UF-SPC-01"}, want: []string{"UF-SPC-01 api/steady", "UF-SPC-01 cli/steady", "UF-SPC-01 shell/steady"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			jobs, _, err := flow.Plan(files, time.Now(), settings(t, tc.env))
			require.ErrorIs(t, err, tc.wantErr)
			require.Equal(t, tc.want, ids(jobs))
		})
	}
}

func TestPlanSkipsQuarantinedFlows(t *testing.T) {
	quarantine := fmt.Sprintf("holds:\n  - id: UF-THR-03\n    issue: https://example.com/issues/1\n    since: %s\n    expires: %s\n",
		time.Now().Add(-time.Hour).Format(time.RFC3339), time.Now().Add(24*time.Hour).Format(time.RFC3339))
	jobs, _, err := flow.Plan(suite(quarantine, twoFlowFiles()), time.Now(), settings(t, nil))
	require.NoError(t, err)
	for _, listed := range ids(jobs) {
		require.False(t, strings.HasPrefix(listed, "UF-THR-03"), listed)
	}
}

func TestPlanGate(t *testing.T) {
	expired := fmt.Sprintf("holds:\n  - id: UF-THR-03\n    issue: https://example.com/issues/1\n    since: %s\n    expires: %s\n",
		time.Now().Add(-48*time.Hour).Format(time.RFC3339), time.Now().Add(-time.Hour).Format(time.RFC3339))
	reader := scenarioFile("UF-SPC-01", "[api]", "[disk-full]")
	reader = strings.Replace(reader, "post: {action: thread.send}", "get: {action: space.list}", 1)
	reader = strings.Replace(reader, "file: {path: README.md}", "stream: space.changed", 1)
	tests := []struct {
		name    string
		files   fstest.MapFS
		wantErr error
	}{
		{name: "an id without a scenario", files: suite("holds: []\n", map[string]string{"SPC/UF-SPC-01.yaml": twoFlowFiles()["SPC/UF-SPC-01.yaml"]}), wantErr: registry.ErrMissingScenario},
		{name: "a scenario naming an unknown id", files: suite("holds: []\n", map[string]string{
			"SPC/UF-SPC-01.yaml": twoFlowFiles()["SPC/UF-SPC-01.yaml"],
			"THR/UF-THR-03.yaml": twoFlowFiles()["THR/UF-THR-03.yaml"],
			"THR/UF-THR-50.yaml": scenarioFile("UF-THR-50", "[api]", "[]"),
		}), wantErr: registry.ErrUnknownScenario},
		{name: "a retired id that still has a scenario", files: suite("holds: []\n", map[string]string{
			"SPC/UF-SPC-01.yaml": twoFlowFiles()["SPC/UF-SPC-01.yaml"],
			"THR/UF-THR-03.yaml": twoFlowFiles()["THR/UF-THR-03.yaml"],
			"THR/UF-THR-99.yaml": scenarioFile("UF-THR-99", "[api]", "[]"),
		}), wantErr: registry.ErrRetiredScenario},
		{name: "an expired quarantine", files: suite(expired, twoFlowFiles()), wantErr: entry.ErrQuarantineExpired},
		{name: "a variant that does not apply", files: suite("holds: []\n", map[string]string{
			"SPC/UF-SPC-01.yaml": reader,
			"THR/UF-THR-03.yaml": twoFlowFiles()["THR/UF-THR-03.yaml"],
		}), wantErr: matrix.ErrNotApplicable},
		{name: "no registry", files: fstest.MapFS{}, wantErr: os.ErrNotExist},
		{name: "no quarantine file", files: fstest.MapFS{"flows.yaml": {Data: []byte(twoFlows)}}, wantErr: os.ErrNotExist},
		{name: "no scenarios directory", files: suite("holds: []\n", nil), wantErr: os.ErrNotExist},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, _, err := flow.Plan(tc.files, time.Now(), settings(t, nil))
			require.ErrorIs(t, err, tc.wantErr)
		})
	}
}

func TestPlanRefusesAMalformedScenario(t *testing.T) {
	files := suite("holds: []\n", map[string]string{"SPC/UF-SPC-01.yaml": "id: [", "THR/UF-THR-03.yaml": ""})
	_, _, err := flow.Plan(files, time.Now(), settings(t, nil))
	require.Error(t, err)
}

type failingWriter struct{}

func (failingWriter) Write(
	[]byte,
) (
	int,
	error,
) {
	return 0, errBoom
}

func TestConclude(t *testing.T) {
	steady := verdict.Job{Case: verdict.Case{ID: "UF-SPC-01", Surface: "api", Variant: "steady"}}
	outcomes := []verdict.Outcome{
		{Job: steady, Status: verdict.StatusPassed},
		{Job: steady, Status: verdict.StatusFailed, Err: errBoom},
		{Job: verdict.Job{Case: verdict.Case{ID: "UF-SPC-02", Surface: "cli", Variant: "steady"}}, Status: verdict.StatusSkipped, Err: verdict.ErrSkipped},
	}
	var report bytes.Buffer
	failed, err := flow.Conclude(&report, result.PlatformLinux, outcomes)
	require.NoError(t, err)
	require.Len(t, failed, 1)
	require.ErrorIs(t, failed[0].Err, errBoom)
	results, err := junit.ParseJUnit(&report)
	require.NoError(t, err)
	require.Len(t, results, 2)
	require.False(t, results[0].Passed)

	_, err = flow.Conclude(failingWriter{}, result.PlatformLinux, outcomes)
	require.ErrorIs(t, err, errBoom)
}

func TestFlows(t *testing.T) {
	binary, err := daemon.LocateBinary(os.Getenv)
	if err != nil {
		t.Skipf("the black-box suite drives a built crowbar: %v", err)
	}
	config, err := choice.SettingsFromEnv(os.Getenv)
	require.NoError(t, err)
	jobs, notApplicable, err := planLive(config)
	require.NoError(t, err)
	failed := runLive(t, binary, config, jobs, notApplicable)
	for _, outcome := range failed {
		t.Errorf("%s %s: %v", outcome.Job.Case.ID, outcome.Job.Case.Name(), outcome.Err)
	}
}

func planLive(
	config choice.Settings,
) (
	jobs []verdict.Job,
	notApplicable []verdict.Outcome,
	err error,
) {
	if config.Version == daemon.V0 {
		return flow.PlanBaseline(os.DirFS("."), time.Now(), config)
	}
	return flow.Plan(os.DirFS("."), time.Now(), config)
}

func runLive(
	t *testing.T,
	binary daemon.Binary,
	config choice.Settings,
	jobs []verdict.Job,
	extra []verdict.Outcome,
) []verdict.Outcome {
	t.Helper()
	fixtures, err := filepath.Abs("fixture")
	require.NoError(t, err)
	testdata := stageTestdata(t, jobs)
	tables, err := binding.Load(os.DirFS("binding"))
	require.NoError(t, err)
	artifacts := config.Artifacts
	if artifacts == "" {
		artifacts = t.TempDir()
	}
	runner := live.NewLive(live.Config{
		Binary:    binary,
		Builds:    developBuilds(t),
		Version:   config.Version,
		Timeouts:  engine.DefaultTimeouts(),
		Scratch:   t.TempDir(),
		Fixtures:  fixtures,
		Testdata:  testdata,
		Artifacts: stage.Artifacts{Dir: artifacts},
		Resolver:  tables,
		Start:     boot.StartProcess,
		DiskFull:  volume.NewLimitedMounter(diskFullBytes, mount.NewLimited),
		SlowFS:    volume.NewSlowMounter(slow.Delay(slowFSDelay)),
		Launch:    shell.NewLauncher(shell.ConfigFromEnv(os.Getenv, binary, engine.DefaultTimeouts())),
		WarmCache: true,
	})
	ctx, cancel := context.WithTimeout(context.Background(), config.Deadline)
	defer cancel()
	outcomes := variant.NewRunner(config.Workers, play.NewActor(config.Version, runner)).Run(ctx, jobs)
	platform, err := matrix.PlatformOf(runtime.GOOS)
	require.NoError(t, err)
	failed, err := conclude(t, config.JUnit, platform, append(outcomes, extra...))
	require.NoError(t, err)
	return failed
}

func developBuilds(
	t *testing.T,
) (
	builds map[arrange.HostBuild]daemon.Binary,
) {
	t.Helper()
	locators := map[arrange.HostBuild]func(func(string) string) (daemon.Binary, error){
		arrange.BuildDevelopDev:     daemon.LocateDevelopDev,
		arrange.BuildDevelopRelease: daemon.LocateDevelopRelease,
	}
	builds = map[arrange.HostBuild]daemon.Binary{}
	for hostBuild, locate := range locators {
		binary, err := locate(os.Getenv)
		if errors.Is(err, daemon.ErrNoBinary) {
			continue
		}
		require.NoError(t, err)
		builds[hostBuild] = binary
	}
	return builds
}

func conclude(
	t *testing.T,
	path string,
	platform result.Platform,
	outcomes []verdict.Outcome,
) (
	[]verdict.Outcome,
	error,
) {
	t.Helper()
	if path == "" {
		return flow.Conclude(&bytes.Buffer{}, platform, outcomes)
	}
	report, err := os.Create(filepath.Clean(path))
	require.NoError(t, err)
	defer func() { require.NoError(t, report.Close()) }()
	return flow.Conclude(report, platform, outcomes)
}

func TestTheShippedScenariosLoad(t *testing.T) {
	scenarioFS, err := fs.Sub(os.DirFS("."), scenariosDir)
	require.NoError(t, err)
	found, err := registry.LoadScenarios(scenarioFS)
	require.NoError(t, err)
	require.NotEmpty(t, found)
}

func stageTestdata(
	t *testing.T,
	jobs []verdict.Job,
) string {
	t.Helper()
	staged := t.TempDir()
	require.NoError(t, os.CopyFS(staged, os.DirFS(filepath.Join(scenariosDir, "testdata"))))
	if bundled.NeedsSamples(jobs) {
		guests, err := filepath.Abs(filepath.Join("..", "extkit", "testdata"))
		require.NoError(t, err)
		builder := build.New(command.ExecRun)
		require.NoError(t, bundled.BuildSamples(
			context.Background(),
			builder.Build,
			guests,
			filepath.Join(staged, bundled.ExtensionsDir),
		))
	}
	return staged
}
