package fake

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/extkit/build"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/crowbar"
	"github.com/char2cs/crowbar/api/tests/extkit/fake/world"
	"github.com/char2cs/crowbar/api/tests/extkit/manifest"
	"github.com/char2cs/crowbar/api/tests/extkit/session"
	"github.com/char2cs/crowbar/api/tests/extkit/session/config"
)

const (
	CaseWindow  = 3 * time.Minute
	StuckWindow = 20 * time.Second
)

const (
	migratedStorage = 2
)

func SamplePackage(
	t *testing.T,
	version string,
) string {
	t.Helper()
	return StoragePackage(t, version, 0)
}

func StoragePackage(
	t *testing.T,
	version string,
	storage int,
) string {
	t.Helper()
	return IdentifiedPackage(t, "sample", version, storage)
}

func IdentifiedPackage(
	t *testing.T,
	id string,
	version string,
	storage int,
) string {
	t.Helper()
	dir := t.TempDir()
	source := filepath.Join(dir, "crowbar.extension.yaml")
	spec := "id: " + id + "\nversion: " + version + "\nstorage-version: " + strconv.Itoa(storage) + "\ncontributes:\n  folders:\n    remove: sample.remove\n  actions:\n    - id: sample.make\n    - id: sample.noop\n    - id: sample.retry\n      retry: true\n    - id: sample.import\n      opens: { new-thread: { mode: import } }\n    - id: sample.panel\n      opens: { sidebar: panel }\nevents:\n  subscribe: [space.opened, thread.created]\n"
	require.NoError(t, os.WriteFile(source, []byte(spec), config.FileMode))
	stage := filepath.Join(dir, "stage")
	require.NoError(t, os.MkdirAll(stage, config.DirMode))
	path, err := build.Pack(source, stage, filepath.Join(dir, "out"))
	require.NoError(t, err)
	return path
}

func Subject(
	t *testing.T,
	bug string,
) (
	ctx context.Context,
	sess *session.Session,
	subj manifest.Subject,
) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), CaseWindow)
	t.Cleanup(cancel)
	current := SamplePackage(t, "1.0.0")
	cfg := config.Config{Binary: world.EngineBinary(t, bug), Package: current, HomeEnv: crowbar.HomeEnvName}
	sess, err := session.Open(ctx, cfg, crowbar.ShortDir(t))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, sess.Close(context.WithoutCancel(ctx))) })
	subj, err = manifest.LoadSubject(current)
	require.NoError(t, err)
	subj.Update = SamplePackage(t, "2.0.0")
	subj.Migrate = StoragePackage(t, "3.0.0", migratedStorage)
	subj.Seed = []session.Action{{ID: "sample.make", Values: json.RawMessage(`{"name":"seed"}`), Origin: session.OriginUser}}
	return ctx, sess, subj
}
