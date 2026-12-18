package fs_test

import (
	"os"
	"path/filepath"
	"testing"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/rejection"
)

func TestRename(t *testing.T) {
	fx := newFixture(t)
	path := writeSpaceFile(t, fx, "a", "x")
	destination := filepath.Join(fx.space, "b")
	require.NoError(t, fx.files.Rename(fx.scope, path, destination))
	_, err := os.Stat(path)
	require.ErrorIs(t, err, os.ErrNotExist)
	got, err := os.ReadFile(destination)
	require.NoError(t, err)
	require.Equal(t, "x", string(got))
}

func TestRenameRefusals(t *testing.T) {
	fx := newFixture(t)
	allocated := filepath.Join(fx.home, ".crowbar", "spaces", "s", "ext")
	require.NoError(t, os.MkdirAll(allocated, 0o755))
	scope := brokermodel.Scope{Space: fx.space, Allocated: []string{allocated}}
	source := writeSpaceFile(t, fx, "a", "x")
	tests := []struct {
		name    string
		from    string
		to      string
		wantErr error
	}{
		{name: "across roots", from: source, to: filepath.Join(allocated, "b"), wantErr: rejection.ErrCrossRoot},
		{name: "source outside", from: filepath.Join(fx.home, "x"), to: filepath.Join(fx.space, "y"), wantErr: rejection.ErrPathOutsideRoots},
		{name: "destination outside", from: source, to: filepath.Join(fx.home, "y"), wantErr: rejection.ErrPathOutsideRoots},
		{name: "relative", from: "b", to: "c", wantErr: rejection.ErrPathNotAbsolute},
		{name: "missing source", from: filepath.Join(fx.space, "absent"), to: filepath.Join(fx.space, "z"), wantErr: os.ErrNotExist},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.ErrorIs(t, fx.files.Rename(scope, tt.from, tt.to), tt.wantErr)
		})
	}
}

func TestRenameThroughLinkOut(t *testing.T) {
	fx := newFixture(t)
	source := writeSpaceFile(t, fx, "a", "x")
	require.NoError(t, os.Symlink(fx.home, filepath.Join(fx.space, "link")))
	require.Error(t, fx.files.Rename(fx.scope, source, filepath.Join(fx.space, "link", "a")))
	_, err := os.Stat(filepath.Join(fx.home, "a"))
	require.ErrorIs(t, err, os.ErrNotExist)
}
