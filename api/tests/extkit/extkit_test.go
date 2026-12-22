package extkit_test

import (
	"context"
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
	"github.com/char2cs/crowbar/api/tests/extkit/fake"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world/model"
	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/report"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/config"
)

func TestPackage(t *testing.T) {
	path := flag.Lookup(crowbar.FlagExtension).Value.String()
	if path == "" {
		t.Skip("no -extension: the delivery gate runs only against a built package")
	}
	config, err := config.LoadConfig(os.Args[1:], os.Getenv, crowbar.HomeEnvName)
	require.NoError(t, err)
	subj, err := manifest.LoadSubject(config.Package)
	require.NoError(t, err)
	if file := flag.Lookup(crowbar.FlagSubject).Value.String(); file != "" {
		subj, err = manifest.ApplySubjectFile(subj, file)
		require.NoError(t, err)
	}
	openCtx, cancel := context.WithTimeout(context.Background(), fake.CaseWindow)
	defer cancel()
	sess, err := session.Open(openCtx, config, crowbar.ShortDir(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close(context.Background())) })
	var record report.Report
	for _, step := range extkit.Steps(sess, subj) {
		t.Run(step.Name, func(t *testing.T) { requireStep(t, &record, step) })
	}
	if line := record.Line(); line != "" {
		t.Log(line)
	}
}

func requireStep(
	t *testing.T,
	record *report.Report,
	step extkit.Step,
) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), fake.CaseWindow)
	defer cancel()
	err := step.Run(ctx)
	skip, skipped := report.SkipOf(step.Name, err)
	if !skipped {
		require.NoError(t, err)
		return
	}
	record.Record(skip)
	t.Skip(skip.Reason)
}

func TestPackageRunsStandalone(t *testing.T) {
	self, err := os.Executable()
	require.NoError(t, err)
	pack := fake.SamplePackage(t, "1.0.0")
	subjectFile := filepath.Join(t.TempDir(), "subject.json")
	seed := `{"seed":[{"id":"sample.make","values":{"name":"seed"},"origin":"user"}],"update":"` + fake.SamplePackage(t, "2.0.0") + `","migrate":"` + fake.StoragePackage(t, "3.0.0", 2) + `"}`
	require.NoError(t, os.WriteFile(subjectFile, []byte(seed), 0o600))
	bundled := fake.IdentifiedPackage(t, "git", "1.0.0", 0)
	tests := []struct {
		name    string
		args    []string
		binary  string
		wantOut []string
		wantErr bool
	}{
		{
			name:   "runs every action and event as a named subtest",
			args:   []string{"-extension=" + pack, "-subject=" + subjectFile},
			binary: world.EngineBinary(t, ""),
			wantOut: []string{
				"--- PASS: TestPackage/OffOn", "--- PASS: TestPackage/Rerun/sample.make",
				"--- PASS: TestPackage/Redeliver/space.opened", "--- PASS: TestPackage/KillWrite",
			},
		},
		{
			name:   "steps not applicable to a bundled subject are skipped and listed",
			args:   []string{"-extension=" + bundled},
			binary: world.EngineBinary(t, model.BundledBug+bundled),
			wantOut: []string{
				"--- SKIP: TestPackage/OffOn", "--- SKIP: TestPackage/KillWrite", "--- PASS: TestPackage/Rerun/sample.make",
				"skipped: OffOn (", "KillWrite (", "PASS",
			},
		},
		{
			name:    "missing crowbar binary fails with the no-binary text",
			args:    []string{"-extension=" + pack},
			wantOut: []string{config.ErrNoBinary.Error()},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := runPackageProcess(t, self, tt.args, tt.binary)
			require.Equal(t, tt.wantErr, err != nil, out)
			requireContainsAll(t, out, tt.wantOut)
		})
	}
}

func requireContainsAll(
	t *testing.T,
	out string,
	wants []string,
) {
	t.Helper()
	for _, want := range wants {
		require.Contains(t, out, want)
	}
}

func runPackageProcess(
	t *testing.T,
	self string,
	args []string,
	binary string,
) (
	out string,
	err error,
) {
	t.Helper()
	args = append([]string{"-test.v"}, args...)
	if binary != "" {
		args = append(args, "-crowbar="+binary)
	}
	cmd := exec.CommandContext(t.Context(), self, args...)
	cmd.Env = append(os.Environ(), "CROWBAR_EXTKIT_BIN=")
	raw, err := cmd.CombinedOutput()
	return string(raw), err
}

func TestMain(m *testing.M) {
	world.Main(m)
}
