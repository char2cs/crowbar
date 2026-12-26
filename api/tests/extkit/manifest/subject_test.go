package manifest_test

import (
	"archive/zip"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/fake"
	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
)

func TestLoadSubject(t *testing.T) {
	bare := filepath.Join(t.TempDir(), "bare.crowbar-ext")
	file, err := os.Create(bare)
	require.NoError(t, err)
	archive := zip.NewWriter(file)
	_, err = archive.Create("other.txt")
	require.NoError(t, err)
	require.NoError(t, archive.Close())
	require.NoError(t, file.Close())
	good := fake.SamplePackage(t, "1.2.3")
	tests := []struct {
		name    string
		path    string
		want    manifest.Subject
		wantErr error
	}{
		{
			name: "declared actions and subscribed events",
			path: good,
			want: manifest.Subject{
				Package: good,
				ID:      "sample",
				Version: "1.2.3",
				Actions: []string{"sample.make", "sample.noop", "sample.retry", "sample.import", "sample.panel"},
				Events:  []string{"space.opened", "thread.created"},
				Remove:  "sample.remove",
				Retries: []string{"sample.retry"},
				Opening: []string{"sample.import", "sample.panel"},
			},
		},
		{name: "package without manifest", path: bare, want: manifest.Subject{}, wantErr: manifest.ErrNoManifest},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := manifest.LoadSubject(tt.path)
			require.ErrorIs(t, err, tt.wantErr)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestLoadSubjectRefusesMissingPackage(t *testing.T) {
	_, err := manifest.LoadSubject(filepath.Join(t.TempDir(), "absent.crowbar-ext"))
	require.Error(t, err)
}

func TestApplySubjectFile(t *testing.T) {
	base := manifest.Subject{Package: "p.crowbar-ext", ID: "sample", Version: "1.0.0", Actions: []string{"sample.make"}}
	tests := []struct {
		name    string
		content string
		want    manifest.Subject
	}{
		{
			name:    "seed inputs update and migrate",
			content: `{"repos":["a","b/c"],"seed":[{"id":"sample.make","origin":"user"}],"pending":["hello"],"inputs":{"sample.make":{"name":"x"}},"update":"u.crowbar-ext","migrate":"m.crowbar-ext"}`,
			want: manifest.Subject{
				Package: "p.crowbar-ext",
				ID:      "sample",
				Version: "1.0.0",
				Actions: []string{"sample.make"},
				Repos:   []string{"a", "b/c"},
				Seed:    []session.Action{{ID: "sample.make", Origin: session.OriginUser}},
				Pending: []string{"hello"},
				Inputs:  map[string]json.RawMessage{"sample.make": json.RawMessage(`{"name":"x"}`)},
				Update:  "u.crowbar-ext",
				Migrate: "m.crowbar-ext",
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
	base manifest.Subject,
	content string,
	want manifest.Subject,
) {
	t.Helper()
	got, err := manifest.ApplySubjectFile(base, writeSubjectFile(t, content))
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

func TestApplySubjectFileRefusesMalformedJSON(t *testing.T) {
	_, err := manifest.ApplySubjectFile(manifest.Subject{}, writeSubjectFile(t, `{`))
	require.Error(t, err)
}

func TestApplySubjectFileRefusesMissingFile(t *testing.T) {
	_, err := manifest.ApplySubjectFile(manifest.Subject{}, filepath.Join(t.TempDir(), "absent.json"))
	require.Error(t, err)
}
