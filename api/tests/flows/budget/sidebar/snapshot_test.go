package sidebar

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/tests/flows/binding"
)

func TestSnapshotsReadTheGrownSidebar(t *testing.T) {
	answer := growing(snapshotRows)
	open := &fakeSession{answer: func(
		request binding.Request,
	) string {
		if request.Path == "/v1/spaces/s1/decorations" {
			return subtitles(oneLine, "a")
		}
		return answer(request)
	}}
	verdict, err := snapshots(context.Background(), sidebar{open: open, where: sessionTarget()})
	require.NoError(t, err)
	require.Equal(t, reads, verdict.Count)
	require.Equal(t, "2002 rows, 1 decoration entries", verdict.Detail)
}

func TestGrowAddsTheThreadsStillMissing(t *testing.T) {
	open := &fakeSession{answer: growing(snapshotRows - 3)}
	require.NoError(t, grow(context.Background(), sidebar{open: open, where: sessionTarget()}))
	require.Len(t, open.asked, 2)
	require.Contains(t, open.asked[1], http.MethodPost)
}

func TestSnapshotsRefuseAShortSidebar(t *testing.T) {
	open := &fakeSession{answer: growing(snapshotRows - 3)}
	_, err := snapshots(context.Background(), sidebar{open: open, where: sessionTarget()})
	require.ErrorIs(t, err, errShortSidebar)
}

func TestSnapshotsRefuseAWorktreeWithoutItsSubtitle(t *testing.T) {
	answer := growing(snapshotRows)
	open := &fakeSession{answer: func(
		request binding.Request,
	) string {
		if request.Path == "/v1/spaces/s1/decorations" {
			return subtitles(oneLine, "a")
		}
		return answer(request)
	}}
	held := sidebar{open: open, where: sessionTarget(), trees: []worktree{{folder: "a"}, {folder: "b"}}}
	_, err := snapshots(context.Background(), held)
	require.ErrorIs(t, err, errUndecorated)
}
