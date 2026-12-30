package follow_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/filechange"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/model"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/follow"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file/internal/watch/internal/subtree"
)

func (r *rig) listeningTrees(
	root string,
	anchor subtree.Anchor,
) (
	tree follow.Tree,
	err error,
) {
	seen := files{changed: make(chan string, 32)}
	return subtree.New("key", root, nil, skipped{}, model.ReportStale, seen, anchor)
}

func TestTree_LooksAgainWithoutReportingWhenNothingMoved(t *testing.T) {
	r := newRig(t)
	r.mkdir("root")
	tree, err := follow.NewTree(r.root, r.listeningTrees, r.lookout, func(change filechange.Type) { r.changes <- change })
	require.NoError(t, err)
	t.Cleanup(tree.Stop)
	require.NoError(t, tree.Start(t.Context()))

	require.NoError(t, os.Chmod(r.root, 0o700))
	r.remove("root")

	assert.Equal(t, filechange.Deleted, <-r.changes)
}

func TestTree_ArmsAgainWhenAPermissionOnItsPathChanges(t *testing.T) {
	r := newRig(t)
	r.mkdir("root")
	tree, err := follow.NewTree(r.root, r.listeningTrees, r.lookout, func(change filechange.Type) { r.changes <- change })
	require.NoError(t, err)
	t.Cleanup(tree.Stop)
	require.NoError(t, tree.Start(t.Context()))

	require.NoError(t, os.Chmod(r.base, 0o711))

	assert.Equal(t, filechange.Created, <-r.changes)
}
