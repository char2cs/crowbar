package gitlink_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/gitlink"
)

type fakeTree struct {
	failure error
	stopped bool
}

func (f *fakeTree) Start(
	context.Context,
) error {
	return f.failure
}

func (f *fakeTree) Retire() {}

func (f *fakeTree) Stop() {
	f.stopped = true
}

func writeHead(
	t *testing.T,
	path string,
) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, []byte("ref: refs/heads/main\n"), 0o600))
}

func TestProcHearsTheHeadWhileItsTreeRuns(t *testing.T) {
	head := filepath.Join(t.TempDir(), "HEAD")
	writeHead(t, head)
	heard := make(chan filechange.Type, 16)
	tree := &fakeTree{}
	proc := gitlink.NewProc(tree, head, func(change filechange.Type) { heard <- change })
	require.NoError(t, proc.Start(context.Background()))

	writeHead(t, head)

	select {
	case <-heard:
	case <-time.After(10 * time.Second):
		require.FailNow(t, "the head write was not heard")
	}
	proc.Stop()
	assert.True(t, tree.stopped)
}

func TestProcThatCannotStartItsTreeSaysSo(t *testing.T) {
	failure := errors.New("no tree")
	proc := gitlink.NewProc(&fakeTree{failure: failure}, filepath.Join(t.TempDir(), "HEAD"), func(filechange.Type) {})

	err := proc.Start(context.Background())

	require.ErrorIs(t, err, failure)
	proc.Stop()
}
