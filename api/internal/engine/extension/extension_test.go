package extension_test

import (
	"context"
	"errors"
	"go/build"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/broker"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/extension/runtime"
)

const (
	holdScript = `trap 'echo term > "$1"' TERM; echo ready; while :; do sleep 100 & wait $!; done`
	termMarker = "term\n"
)

func (r *rig) hold(
	t *testing.T,
) (
	proc *broker.Process,
	marker string,
) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	marker = filepath.Join(dir, "marker")
	proc, err = r.broker.Run(t.Context(), broker.Spec{
		Owner:    demoID,
		Template: "sh",
		Program:  "sh",
		Args:     []string{"-c", holdScript, "sh", marker},
		Dir:      dir,
		Roots:    []string{dir},
		Origin:   domain.UserOrigin(),
	})
	require.NoError(t, err)
	t.Cleanup(proc.Drop)
	_, err = proc.Read(t.Context())
	require.NoError(t, err)
	return proc, marker
}

func readFile(
	t *testing.T,
	path string,
) string {
	t.Helper()
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(content)
}

func TestLifecycle(t *testing.T) {
	r := newRig(t)
	r.install(t)

	require.ErrorIs(t, r.callTimes(t, 1), model.ErrUnavailable)

	require.NoError(t, r.ext.Enable(t.Context(), demoID))
	require.NoError(t, r.callTimes(t, 1))
	require.Equal(t, 1, r.guest.instances())

	r.guest.failure = &runtime.CrashError{Action: "action", Cause: errors.New("trap")}
	require.ErrorIs(t, r.callTimes(t, 1), model.ErrFailed)
	r.guest.failure = nil
	require.ErrorIs(t, r.callTimes(t, 1), model.ErrUnavailable)

	r.ext.Restart(demoID)
	require.NoError(t, r.callTimes(t, 1))

	require.NoError(t, r.ext.Disable(t.Context(), demoID))
	require.ErrorIs(t, r.callTimes(t, 1), model.ErrUnavailable)

	require.NoError(t, r.ext.Remove(t.Context(), demoID))
	require.NoDirExists(t, filepath.Join(r.home, string(demoID)))
	require.Nil(t, r.held(t))
}

func TestStatus_CountsCallsATimeoutAndACrash(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	require.NoError(t, r.callTimes(t, 1))
	r.guest.failure = runtime.ErrWallClock
	require.ErrorIs(t, r.callTimes(t, 1), runtime.ErrWallClock)
	r.guest.failure = &runtime.CrashError{Action: "action", Cause: runtime.ErrWallClock}
	require.Error(t, r.callTimes(t, 1))

	status, err := r.ext.Status(demoID)

	require.NoError(t, err)
	require.Equal(t, uint64(3), status.Calls)
	require.Equal(t, uint64(2), status.Timeouts)
	require.Equal(t, uint64(1), status.Crashes)
	require.Equal(t, "wall-clock", status.LastLimit)
	require.Equal(t, 3, status.CacheEntries)
	require.Positive(t, status.P95)
}

func TestDefaultLimits_DrainTenSecondsThenSigtermAndFiveSecondsThenSigkill(t *testing.T) {
	limits := broker.DefaultLimits()

	require.Equal(t, 10*time.Second, limits.DrainWait)
	require.Equal(t, 5*time.Second, limits.Grace)
}

func TestStops_DrainThenSigtermThenSigkill(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
	}{
		{"disable", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			require.NoError(t, r.ext.Disable(t.Context(), demoID))
		}},
		{"update", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			_, err := r.installAt(t, nextVersion, identity)
			require.NoError(t, err)
		}},
		{"revoke", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			grantID := firstGrant(t, r)
			require.NoError(t, r.ext.Approve(t.Context(), grantID, decision()))
			require.NoError(t, r.ext.Revoke(t.Context(), grantID, decision()))
		}},
		{"shutdown", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			require.NoError(t, r.ext.Shutdown(t.Context()))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			require.NoError(t, r.callTimes(t, 1))
			proc, marker := r.hold(t)

			tt.run(t, r)

			_, err := proc.Wait(t.Context())
			require.ErrorIs(t, err, model.ErrCancelled)
			require.Equal(t, termMarker, readFile(t, marker))
		})
	}
}

func TestStops_Uninstall(t *testing.T) {
	r := newRig(t)
	r.turnOn(t)
	require.NoError(t, r.ext.Disable(t.Context(), demoID))
	proc, marker := r.hold(t)

	require.NoError(t, r.ext.Remove(t.Context(), demoID))

	_, err := proc.Wait(t.Context())
	require.ErrorIs(t, err, model.ErrCancelled)
	require.Equal(t, termMarker, readFile(t, marker))
}

func TestNew(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T, r *rig)
	}{
		{"starts with nothing installed", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			require.Empty(t, r.ext.Catalogue().Interfaces)
		}},
		{"shuts down once", func(
			t *testing.T,
			r *rig,
		) {
			t.Helper()
			require.NoError(t, r.ext.Shutdown(context.Background()))
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.run(t, newRig(t))
		})
	}
}

const (
	moduleInternal = "github.com/char2cs/crowbar/api/internal/"
	rootImport     = moduleInternal + "engine/extension"
)

func importsOf(
	t *testing.T,
	dir string,
) (
	imports []string,
) {
	t.Helper()
	pkg, err := build.ImportDir(dir, 0)
	var empty *build.NoGoError
	if errors.As(err, &empty) {
		return nil
	}
	require.NoError(t, err)
	return slices.Concat(pkg.Imports, pkg.TestImports, pkg.XTestImports)
}

func TestRoot_ImportsOnlyItsStagesItsPortAndItsSubEngineRoots(t *testing.T) {
	allowed := []string{
		moduleInternal + "domain",
		rootImport + "/internal/",
		rootImport + "/port",
		rootImport + "/registry",
		rootImport + "/runtime",
		rootImport + "/broker",
	}
	pkg, err := build.ImportDir(".", 0)
	require.NoError(t, err)
	var offenders []string
	for _, imported := range pkg.Imports {
		inModule := strings.HasPrefix(imported, moduleInternal)
		permitted := slices.ContainsFunc(allowed, func(prefix string) bool {
			return strings.HasPrefix(imported, prefix)
		})
		if inModule && !permitted {
			offenders = append(offenders, imported)
		}
	}

	require.Empty(t, offenders)
}

func TestStages_NeverImportTheRoot(t *testing.T) {
	var offenders []string
	for _, tree := range []string{"internal", "port", "registry", "runtime", "broker"} {
		offenders = append(offenders, rootImporters(t, tree)...)
	}

	require.Empty(t, offenders)
}

func rootImporters(
	t *testing.T,
	tree string,
) (
	offenders []string,
) {
	t.Helper()
	walk := func(
		path string,
		entry fs.DirEntry,
		err error,
	) error {
		if err != nil || !entry.IsDir() {
			return err
		}
		if slices.Contains(importsOf(t, path), rootImport) {
			offenders = append(offenders, path)
		}
		return nil
	}
	require.NoError(t, filepath.WalkDir(tree, walk))
	return offenders
}
