package fs_test

import (
	"os"
	"path/filepath"
	"testing"

	brokermodel "github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/model"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/broker/internal/fs"
)

type fixture struct {
	files *fs.Files
	home  string
	space string
	scope brokermodel.Scope
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	require.NoError(t, err)
	home := filepath.Join(base, "home")
	space := filepath.Join(base, "space")
	require.NoError(t, os.MkdirAll(home, 0o755))
	require.NoError(t, os.MkdirAll(space, 0o755))
	files, err := fs.New(home)
	require.NoError(t, err)
	return fixture{files: files, home: home, space: space, scope: brokermodel.Scope{Space: space}}
}

func TestNew(t *testing.T) {
	_, err := fs.New(t.TempDir())
	require.NoError(t, err)
}

func TestNewMissingHome(t *testing.T) {
	_, err := fs.New(filepath.Join(t.TempDir(), "absent"))
	require.Error(t, err)
}
