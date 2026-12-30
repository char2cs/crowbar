package ext

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/char2cs/crowbar/api/cmd/crowbar/ext/internal/output"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	populatedEngine = `{"success":true,"data":{"extensions":[
{"id":"git","desired":"disabled","state":"off","version":"1.0.0","digest":"g","bundled":true},
{"id":"busy","desired":"enabled","state":"running","version":"2.0.0","digest":"b"},
{"id":"quill","desired":"disabled","state":"off","version":"1.2.0","digest":"q"}
]}}`
	emptyEngine  = `{"success":true,"data":{"extensions":[]}}`
	deletedReply = `{"success":true,"data":{"id":"quill"}}`
)

func populatedRecords() []string {
	return []string{
		`{"ID":"git","Desired":"disabled","State":"off","Current":{"Version":"1.0.0","Digest":"g"},"Bundled":true}`,
		`{"ID":"busy","Desired":"enabled","State":"running","Current":{"Version":"2.0.0","Digest":"b"}}`,
		`{"ID":"quill","Desired":"disabled","State":"off","Current":{"Version":"1.2.0","Digest":"q"}}`,
	}
}

type uninstallCase struct {
	name     string
	id       string
	want     string
	wantExit int
}

func decisions(
	removed string,
) []uninstallCase {
	return []uninstallCase{
		{name: "an extension that is off", id: "quill", want: "quill 1.2.0 " + removed + "\n"},
		{name: "unknown id", id: "ghost", want: "ghost not-installed\n"},
		{name: "one that came with Crowbar, even while it is off", id: "git", wantExit: 16},
		{name: "an extension that is on", id: "busy", wantExit: 15},
	}
}

func (c uninstallCase) assert(
	t *testing.T,
	err error,
	out string,
) {
	t.Helper()
	if c.wantExit != 0 {
		require.Error(t, err)
		assert.Equal(t, c.wantExit, ExitCode(err))
		assert.Empty(t, out)
		return
	}
	require.NoError(t, err)
	assert.Equal(t, c.want, out)
}

func TestUninstallThroughARunningEngine(t *testing.T) {
	for _, tc := range decisions("uninstalled") {
		t.Run(tc.name, tc.checkRunning)
	}
}

func (c uninstallCase) checkRunning(t *testing.T) {
	replies := map[string]string{"GET": populatedEngine, "DELETE": deletedReply}
	r, held := withEngine(t, replies)

	err := runUninstall(t.Context(), r.deps, c.id)

	c.assert(t, err, r.out.String())
	wantDeletes, deletes := 0, 0
	if c.id == "quill" {
		wantDeletes = 1
	}
	for _, call := range held.seen() {
		if call.method == "DELETE" {
			deletes++
			assert.Equal(t, "/v1/extensions/quill", call.path)
		}
	}
	assert.Equal(t, wantDeletes, deletes)
}

func TestUninstallPrintsTheNoticeOfTheEngine(
	t *testing.T,
) {
	noted := `{"success":true,"data":{"id":"quill","notice":"passwords may remain"}}`
	r, _ := withEngine(t, map[string]string{"GET": populatedEngine, "DELETE": noted})
	var warned strings.Builder
	r.deps.warn = &warned

	require.NoError(t, runUninstall(t.Context(), r.deps, "quill"))

	assert.Equal(t, "passwords may remain\n", warned.String())
	assert.Equal(t, "quill 1.2.0 uninstalled\n", r.out.String())
}

func TestUninstallFromAnEmptyEngine(t *testing.T) {
	r, _ := withEngine(t, reply(emptyEngine))
	r.deps.emit = output.JSON()

	err := runUninstall(t.Context(), r.deps, "quill")

	require.NoError(t, err)
	assert.JSONEq(t, `{"id":"quill","version":"","state":"not-installed"}`, r.out.String())
}

func TestUninstallWithNoEngineDecidesFromTheDatabase(t *testing.T) {
	for _, tc := range decisions("queued") {
		t.Run(tc.name, tc.checkQueued)
	}
}

func (c uninstallCase) checkQueued(t *testing.T) {
	r := noEngine(t)
	seedRecords(t, r.home, populatedRecords()...)

	err := runUninstall(t.Context(), r.deps, c.id)

	c.assert(t, err, r.out.String())
	if c.id != "quill" {
		assert.Empty(t, incomingNames(t, r.home))
		return
	}
	raw, readErr := os.ReadFile(filepath.Join(r.home, "extensions", "incoming", "uninstall-quill.json"))
	require.NoError(t, readErr)
	assert.JSONEq(t, `{"id":"quill","version":"1.2.0","digest":"q"}`, string(raw))
}

func TestUninstallWithNoEngineAndNoDatabaseFindsNothing(t *testing.T) {
	r := noEngine(t)

	err := runUninstall(t.Context(), r.deps, "quill")

	require.NoError(t, err)
	assert.Equal(t, "quill not-installed\n", r.out.String())
	assert.Empty(t, incomingNames(t, r.home))
}
