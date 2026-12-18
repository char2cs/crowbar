package process_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
)

type dirCase struct {
	name    string
	dir     string
	roots   []string
	want    error
	wantPwd string
}

func checkDir(
	t *testing.T,
	fx fixture,
	tt dirCase,
) {
	t.Helper()
	spec := fx.shell(ownerA, `pwd -P`)
	spec.Dir, spec.Roots = tt.dir, tt.roots
	proc, err := fx.runner.Run(context.Background(), spec)
	require.ErrorIs(t, err, tt.want)
	if tt.want != nil {
		return
	}
	t.Cleanup(proc.Drop)
	require.Equal(t, tt.wantPwd+"\n", collect(t, proc).stdout)
}

func TestRunWorkingDirectory(t *testing.T) {
	fx := newFixture(t, testLimits())
	inside := filepath.Join(fx.dir, "inside")
	require.NoError(t, os.Mkdir(inside, 0o755))
	sibling := fx.dir + "x"
	require.NoError(t, os.Mkdir(sibling, 0o755))
	t.Cleanup(func() { require.NoError(t, os.Remove(sibling)) })
	outside, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	link := filepath.Join(fx.dir, "link")
	require.NoError(t, os.Symlink(outside, link))
	tests := []dirCase{
		{name: "root itself", dir: fx.dir, roots: []string{fx.dir}, wantPwd: fx.dir},
		{name: "below the root", dir: inside, roots: []string{fx.dir}, wantPwd: inside},
		{name: "second root", dir: outside, roots: []string{fx.dir, outside}, wantPwd: outside},
		{name: "relative", dir: "inside", roots: []string{fx.dir}, want: rejection.ErrWorkdirNotAbsolute},
		{name: "outside every root", dir: outside, roots: []string{fx.dir}, want: rejection.ErrWorkdirOutsideRoots},
		{name: "symlink out of the root", dir: link, roots: []string{fx.dir}, want: rejection.ErrWorkdirOutsideRoots},
		{name: "no roots", dir: fx.dir, want: rejection.ErrWorkdirOutsideRoots},
		{name: "sibling with the same prefix", dir: sibling, roots: []string{fx.dir}, want: rejection.ErrWorkdirOutsideRoots},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) { checkDir(t, fx, tt) })
	}
}
