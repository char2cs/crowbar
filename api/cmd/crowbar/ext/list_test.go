package ext

import (
	"database/sql"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/char2cs/crowbar/api/cmd/crowbar/ext/internal/output"
	"github.com/char2cs/crowbar/api/internal/testutil"

	glebarez "github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const engineList = `{"success":true,"data":{"extensions":[
{"id":"git","desired":"enabled","state":"idle","version":"1.0.0","digest":"g"},
{"id":"quill","desired":"disabled","state":"off","version":"1.2.0","digest":"q"},
{"id":"broken","desired":"disabled","state":"queue-failed","reason":"bad package: files: x"}
],"safeMode":{}}}`

func seedRecords(
	t *testing.T,
	home string,
	bodies ...string,
) {
	t.Helper()
	db, err := sql.Open(glebarez.DriverName, filepath.Join(home, extensionDatabase))
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), "CREATE TABLE registry_records (key TEXT PRIMARY KEY, body BLOB)")
	require.NoError(t, err)
	for i, body := range bodies {
		_, err = db.ExecContext(t.Context(), "INSERT INTO registry_records (key, body) VALUES (?, ?)", string(rune('a'+i)), body)
		require.NoError(t, err)
	}
	require.NoError(t, db.Close())
}

func installedOnDisk(
	t *testing.T,
	home string,
	id string,
	version string,
	manifest string,
) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Join(home, "extensions", id, version), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(home, "extensions", id, ".current"), []byte(version+"\n\n"), 0o600))
	require.NoError(t, os.WriteFile(filepath.Join(home, "extensions", id, version, "crowbar.extension.yaml"), []byte(manifest), 0o600))
}

type listCase struct {
	name   string
	asJSON bool
	want   string
}

func TestListPrintsWhatTheRunningEngineHolds(t *testing.T) {
	tests := []listCase{
		{
			name: "table with author and queue-failed reason",
			want: "ID      VERSION  AUTHOR  STATE\n" +
				"git     1.0.0            idle\n" +
				"quill   1.2.0    Ada     off\n" +
				"broken                   queue-failed: bad package: files: x",
		},
		{
			name:   "json shape",
			asJSON: true,
			want: `[{"id":"git","version":"1.0.0","state":"idle"},{"id":"quill","version":"1.2.0","state":"off"},` +
				`{"id":"broken","version":"","state":"queue-failed: bad package: files: x"}]`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c listCase) check(t *testing.T) {
	r, held := withEngine(t, reply(engineList))
	installedOnDisk(t, r.home, "quill", "1.2.0", "author: Ada\n")
	if c.asJSON {
		r.deps.emit = output.JSON()
	}

	err := runList(t.Context(), r.deps)

	require.NoError(t, err)
	assertListed(t, c, r.out.String())
	assert.Equal(t, []seen{{method: "GET", path: "/v1/extensions"}}, held.seen())
}

func assertListed(
	t *testing.T,
	c listCase,
	got string,
) {
	t.Helper()
	if c.asJSON {
		assert.JSONEq(t, c.want, got)
		return
	}
	assert.Equal(t, c.want+"\n", got)
}

type offlineListCase struct {
	name string
	seed []string
	want string
}

func TestListWithNoEngineReadsTheDatabase(t *testing.T) {
	tests := []offlineListCase{
		{name: "nothing installed", want: "[]"},
		{
			name: "records with their states",
			seed: []string{
				`{"ID":"quill","Desired":"disabled","State":"off","Current":{"Version":"1.2.0","Digest":"q"}}`,
				`{"ID":"broken","Desired":"disabled","State":"queue-failed","Reason":"needs a newer Crowbar"}`,
			},
			want: `[{"id":"quill","version":"1.2.0","state":"off"},{"id":"broken","version":"","state":"queue-failed: needs a newer Crowbar"}]`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c offlineListCase) check(t *testing.T) {
	r := noEngine(t)
	r.deps.emit = output.JSON()
	if c.seed != nil {
		seedRecords(t, r.home, c.seed...)
	}

	err := runList(t.Context(), r.deps)

	require.NoError(t, err)
	assert.JSONEq(t, c.want, r.out.String())
}

func TestListSurvivesACorruptManifest(t *testing.T) {
	tests := []listCase{
		{
			name: "table leaves the author blank",
			want: "ID      VERSION  AUTHOR  STATE\n" +
				"git     1.0.0            idle\n" +
				"quill   1.2.0            off\n" +
				"broken                   queue-failed: bad package: files: x",
		},
		{
			name:   "json does not read manifests",
			asJSON: true,
			want: `[{"id":"git","version":"1.0.0","state":"idle"},{"id":"quill","version":"1.2.0","state":"off"},` +
				`{"id":"broken","version":"","state":"queue-failed: bad package: files: x"}]`,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.checkCorrupt)
	}
}

func (c listCase) checkCorrupt(t *testing.T) {
	r, _ := withEngine(t, reply(engineList))
	installedOnDisk(t, r.home, "quill", "1.2.0", "author: [unterminated\n")
	if c.asJSON {
		r.deps.emit = output.JSON()
	}

	err := runList(t.Context(), r.deps)

	require.NoError(t, err)
	assertListed(t, c, r.out.String())
}

func TestEngineThatAcceptsButNeverAnswersExitsNineteen(t *testing.T) {
	release := make(chan struct{})
	socket := testutil.ServeUnix(t, http.HandlerFunc(func(
		_ http.ResponseWriter,
		_ *http.Request,
	) {
		<-release
	}))
	t.Cleanup(func() { close(release) })
	r := newRig(t, socket, 50*time.Millisecond)

	err := runList(t.Context(), r.deps)

	require.Error(t, err)
	assert.Equal(t, 19, ExitCode(err))
	assert.Contains(t, err.Error(), "did not answer")
}

func TestEngineAnswersThatAreNotEnvelopesFail(t *testing.T) {
	r, _ := withEngine(t, reply(`<html>`))

	err := runList(t.Context(), r.deps)

	require.Error(t, err)
	assert.Equal(t, 1, ExitCode(err))
}
