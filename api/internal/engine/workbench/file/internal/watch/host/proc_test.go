package host_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/document"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/host"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/fake"
)

func TestNewFileProc_HostFollowsRealFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "doc.md")
	require.NoError(t, os.WriteFile(path, []byte("a"), 0o600))
	rec := fake.NewRecorder()
	host := host.NewHost(t.Context(), rec, host.NewFileProc)
	t.Cleanup(host.Close)
	require.NoError(t, host.Watch(path))

	require.NoError(t, os.WriteFile(path, []byte("b"), 0o600))

	evt := rec.WaitFor(fake.PathIs(path))
	assert.Equal(t, document.AuthorityHost, evt.Authority)
}
