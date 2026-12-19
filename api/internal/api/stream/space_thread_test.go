package stream_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
)

func TestSpaceDeltas_ATurnReachesTheSpaceAsThreadInfo(t *testing.T) {
	scope := stream.Scope{Kind: stream.ScopeSpace, Key: "s1"}
	infos := &fakeThreadInfos{}
	tree := &fakeSpaceTree{snapshot: spaceTree()}
	deltas := stream.NewSpaceDeltas(stream.NewSourceSpace(tree, infos), tree)
	fact := event.Fact{Name: event.ThreadChanged, Space: "s1", Target: "t1", Seq: 12}
	turn := []struct {
		name string
		info threadview.Info
		want string
	}{
		{"the turn starts", threadview.Info{SpaceID: "s1", FolderID: "f1", Title: "count to ten", State: threadview.Running, LastTurn: &threadview.Turn{ID: "T-1", Status: threadview.TurnRunning}}, `{"thread":"t1","spaceId":"s1","folderId":"f1","order":0,"title":"count to ten","state":"running","lastTurn":{"id":"T-1","status":"running"}}`},
		{"the turn ends", threadview.Info{SpaceID: "s1", FolderID: "f1", Title: "count to ten", State: threadview.Ready, LastTurn: &threadview.Turn{ID: "T-1", Status: threadview.TurnDone, Text: "done"}}, `{"thread":"t1","spaceId":"s1","folderId":"f1","order":0,"title":"count to ten","state":"ready","lastTurn":{"id":"T-1","status":"done","text":"done"}}`},
	}
	for _, step := range turn {
		t.Run(step.name, func(t *testing.T) {
			infos.info = step.info

			got, err := deltas.Deltas(t.Context(), scope, fact)

			require.NoError(t, err)
			require.Len(t, got, 1)
			assert.Equal(t, "thread", got[0].Frame.Kind)
			assert.JSONEq(t, step.want, string(got[0].Frame.Data))
		})
	}
}
