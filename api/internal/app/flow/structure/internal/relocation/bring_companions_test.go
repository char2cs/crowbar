package relocation_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/structure/internal/request"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	domainfolder "github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/tree"
	ledgermove "github.com/char2cs/crowbar/api/internal/domain/ledger/move"
)

func TestBringCompanions(t *testing.T) {
	tests := []struct {
		name   string
		folder string
		want   []ledgermove.Move
	}{
		{"into another folder", "wt2", []ledgermove.Move{
			{RequestID: "r1-below", To: "wt2", ParentID: "talk", By: event.OriginKindUser},
			{RequestID: "r1-deep", To: "wt2", ParentID: "below", By: event.OriginKindUser},
		}},
		{"where they work already", "repo", []ledgermove.Move{}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := companionWorld()

			err := w.mover().BringCompanions(context.Background(), request.BringCompanions{
				Space: spaceID, Thread: "talk", Folder: tc.folder, RequestID: "r1",
			})

			require.NoError(t, err)
			assert.ElementsMatch(t, tc.want, unordered(w.threads.moves))
		})
	}
}

func TestBringCompanions_KeepTheirPositionAmongTheirSiblings(t *testing.T) {
	w := companionWorld()

	err := w.mover().BringCompanions(context.Background(), request.BringCompanions{
		Space: spaceID, Thread: "talk", Folder: "wt2", RequestID: "r1",
	})

	require.NoError(t, err)
	assert.Equal(t, 1, *w.threads.moves[0].Order)
}

func TestBringCompanions_SourceErrorsSurface(t *testing.T) {
	tests := []struct {
		name    string
		breakIt func(*moveWorld)
	}{
		{"tree", func(w *moveWorld) { w.repo.err = errBoom }},
		{"thread record", func(w *moveWorld) { w.threads.err = errBoom }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w := companionWorld()
			tc.breakIt(w)

			err := w.mover().BringCompanions(context.Background(), request.BringCompanions{
				Space: spaceID, Thread: "talk", Folder: "wt2", RequestID: "r1",
			})

			require.ErrorIs(t, err, errBoom)
		})
	}
}

func companionWorld() *moveWorld {
	w := rowsWorld()
	placements := w.repo.tree.Placements()
	placements["git"] = domainfolder.Placement{Folder: "wt", ParentThread: "talk"}
	placements["below"] = domainfolder.Placement{Folder: "repo", ParentThread: "talk", Order: 7}
	placements["deep"] = domainfolder.Placement{Folder: "repo", ParentThread: "below"}
	w.repo.tree = tree.Load(spaceID, w.repo.tree.Folders(), placements)
	return w
}
