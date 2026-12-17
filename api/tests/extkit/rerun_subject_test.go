package extkit_test

import (
	"archive/zip"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit"
)

const (
	caseWindow = 3 * time.Minute
)

func samplePackage(
	t *testing.T,
	version string,
) string {
	t.Helper()
	return storagePackage(t, version, 0)
}

func storagePackage(
	t *testing.T,
	version string,
	storage int,
) string {
	t.Helper()
	return identifiedPackage(t, "sample", version, storage)
}

func identifiedPackage(
	t *testing.T,
	id string,
	version string,
	storage int,
) string {
	t.Helper()
	dir := t.TempDir()
	source := filepath.Join(dir, "crowbar.extension.yaml")
	manifest := "id: " + id + "\nversion: " + version + "\nstorage-version: " + strconv.Itoa(storage) + "\ncontributes:\n  actions:\n    - id: sample.make\n    - id: sample.noop\n    - id: sample.import\n      opens: { new-thread: { mode: import } }\n    - id: sample.panel\n      opens: { sidebar: panel }\nevents:\n  subscribe: [space.opened, thread.created]\n"
	require.NoError(t, os.WriteFile(source, []byte(manifest), 0o600))
	stage := filepath.Join(dir, "stage")
	require.NoError(t, os.MkdirAll(stage, 0o700))
	path, err := extkit.Pack(source, stage, filepath.Join(dir, "out"))
	require.NoError(t, err)
	return path
}

func fakeSubject(
	t *testing.T,
	bug string,
) (
	ctx context.Context,
	session *extkit.HarnessSession,
	subject extkit.RerunSubject,
) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), caseWindow)
	t.Cleanup(cancel)
	current := samplePackage(t, "1.0.0")
	config := extkit.HarnessConfig{Binary: fakeEngineBinary(t, bug), Package: current, HomeEnv: homeEnvName}
	session, err := extkit.Open(ctx, config, shortDir(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, session.Close(context.WithoutCancel(ctx))) })
	subject, err = extkit.LoadSubject(current)
	require.NoError(t, err)
	subject.Update = samplePackage(t, "2.0.0")
	subject.Migrate = storagePackage(t, "3.0.0", 2)
	subject.Seed = []extkit.HarnessAction{{ID: "sample.make", Values: json.RawMessage(`{"name":"seed"}`), Origin: extkit.OriginUser}}
	return ctx, session, subject
}

func TestLoadSubject(t *testing.T) {
	bare := filepath.Join(t.TempDir(), "bare.crowbar-ext")
	file, err := os.Create(bare)
	require.NoError(t, err)
	archive := zip.NewWriter(file)
	_, err = archive.Create("other.txt")
	require.NoError(t, err)
	require.NoError(t, archive.Close())
	require.NoError(t, file.Close())
	good := samplePackage(t, "1.2.3")
	tests := []struct {
		name    string
		path    string
		want    extkit.RerunSubject
		wantErr error
	}{
		{
			name: "declared actions and subscribed events",
			path: good,
			want: extkit.RerunSubject{
				Package: good,
				ID:      "sample",
				Version: "1.2.3",
				Actions: []string{"sample.make", "sample.noop"},
				Events:  []string{"space.opened", "thread.created"},
			},
		},
		{name: "package without manifest", path: bare, want: extkit.RerunSubject{}, wantErr: extkit.ErrNoManifest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := extkit.LoadSubject(tt.path)
			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestLoadSubjectRefusesMissingPackage(t *testing.T) {
	_, err := extkit.LoadSubject(filepath.Join(t.TempDir(), "absent.crowbar-ext"))
	require.Error(t, err)
}

func TestApplySubjectFile(t *testing.T) {
	base := extkit.RerunSubject{Package: "p.crowbar-ext", ID: "sample", Version: "1.0.0", Actions: []string{"sample.make", "sample.retry"}}
	tests := []struct {
		name    string
		content string
		want    extkit.RerunSubject
	}{
		{
			name:    "seed inputs update and migrate",
			content: `{"repos":["a","b/c"],"seed":[{"id":"sample.make","origin":"user"}],"pending":["hello"],"inputs":{"sample.make":{"name":"x"}},"update":"u.crowbar-ext","migrate":"m.crowbar-ext"}`,
			want: extkit.RerunSubject{
				Package: "p.crowbar-ext",
				ID:      "sample",
				Version: "1.0.0",
				Actions: []string{"sample.make", "sample.retry"},
				Repos:   []string{"a", "b/c"},
				Seed:    []extkit.HarnessAction{{ID: "sample.make", Origin: extkit.OriginUser}},
				Pending: []string{"hello"},
				Inputs:  map[string]json.RawMessage{"sample.make": json.RawMessage(`{"name":"x"}`)},
				Update:  "u.crowbar-ext",
				Migrate: "m.crowbar-ext",
			},
		},
		{
			name:    "exclusions leave the actions the subject cannot seed out",
			content: `{"exclude":["sample.retry"]}`,
			want: extkit.RerunSubject{
				Package: "p.crowbar-ext",
				ID:      "sample",
				Version: "1.0.0",
				Actions: []string{"sample.make"},
				Exclude: []string{"sample.retry"},
			},
		},
		{name: "empty object keeps identity", content: `{}`, want: base},
		{name: "identity keys are not overridable", content: `{"ID":"other","Actions":["x"]}`, want: base},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			requireApplied(t, base, tt.content, tt.want)
		})
	}
}

func requireApplied(
	t *testing.T,
	base extkit.RerunSubject,
	content string,
	want extkit.RerunSubject,
) {
	t.Helper()
	got, err := extkit.ApplySubjectFile(base, writeSubjectFile(t, content))
	require.NoError(t, err)
	require.Equal(t, want, got)
}

func writeSubjectFile(
	t *testing.T,
	content string,
) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "subject.json")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o600))
	return path
}

func TestApplySubjectFileRefusesAnExclusionOfNoAction(t *testing.T) {
	base := extkit.RerunSubject{Actions: []string{"sample.make"}}

	_, err := extkit.ApplySubjectFile(base, writeSubjectFile(t, `{"exclude":["sample.typo"]}`))

	require.ErrorIs(t, err, extkit.ErrUnknownExclusion)
}

func TestApplySubjectFileRefusesMalformedJSON(t *testing.T) {
	_, err := extkit.ApplySubjectFile(extkit.RerunSubject{}, writeSubjectFile(t, `{`))
	require.Error(t, err)
}

func TestApplySubjectFileRefusesMissingFile(t *testing.T) {
	_, err := extkit.ApplySubjectFile(extkit.RerunSubject{}, filepath.Join(t.TempDir(), "absent.json"))
	require.Error(t, err)
}
