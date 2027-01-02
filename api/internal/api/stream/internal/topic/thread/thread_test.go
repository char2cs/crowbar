package thread_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/topic/thread"
	"github.com/char2cs/crowbar/api/internal/app/model/folderview"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
)

func TestSpaceThreadOf(t *testing.T) {
	view := folderview.ThreadView{Thread: "t1", Folder: "f1", ParentThread: "t0"}
	created := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		info threadview.Info
		want string
	}{
		{"the turn starts", threadview.Info{SpaceID: "s1", Title: "count to ten", State: threadview.Running, CreatedAt: created, LiveRunnerID: "r1", LastTurn: &threadview.Turn{ID: "T-1", Status: threadview.TurnRunning}}, `{"thread":"t1","spaceId":"s1","folderId":"f1","parentThreadId":"t0","order":0,"title":"count to ten","state":"running","liveRunnerId":"r1","createdAt":"2026-12-22T12:00:00Z","lastTurn":{"id":"T-1","status":"running"}}`},
		{"the turn asks", threadview.Info{SpaceID: "s1", Title: "count to ten", State: threadview.Running, CreatedAt: created, Asking: true}, `{"thread":"t1","spaceId":"s1","folderId":"f1","parentThreadId":"t0","order":0,"title":"count to ten","state":"running","asking":true,"createdAt":"2026-12-22T12:00:00Z"}`},
		{"the turn ends", threadview.Info{SpaceID: "s1", Title: "count to ten", State: threadview.Ready, CreatedAt: created, LastTurn: &threadview.Turn{ID: "T-1", Status: threadview.TurnDone, Text: "done"}}, `{"thread":"t1","spaceId":"s1","folderId":"f1","parentThreadId":"t0","order":0,"title":"count to ten","state":"ready","createdAt":"2026-12-22T12:00:00Z","lastTurn":{"id":"T-1","status":"done","text":"done"}}`},
		{"it is to move to a folder", threadview.Info{SpaceID: "s1", Title: "count to ten", State: threadview.Running, CreatedAt: created, PendingMove: "wt", MovingTo: &folder.Drop{At: folder.Placement{Folder: "f2", ParentThread: "t2", Order: 3}}}, `{"thread":"t1","spaceId":"s1","folderId":"f1","parentThreadId":"t0","order":0,"title":"count to ten","state":"running","createdAt":"2026-12-22T12:00:00Z","pendingMove":"wt","movingTo":{"folderId":"f2","parentThreadId":"t2","order":3}}`},
		{"it is to move out of the folders", threadview.Info{SpaceID: "s1", Title: "count to ten", State: threadview.Running, CreatedAt: created, MovingTo: &folder.Drop{At: folder.Placement{Order: 1}}}, `{"thread":"t1","spaceId":"s1","folderId":"f1","parentThreadId":"t0","order":0,"title":"count to ten","state":"running","createdAt":"2026-12-22T12:00:00Z","movingTo":{"order":1}}`},
		{"it is to move with the thread it is under", threadview.Info{SpaceID: "s1", Title: "count to ten", State: threadview.Running, CreatedAt: created, MovingTo: &folder.Drop{At: folder.Placement{Folder: "f2", Order: folder.NoPosition}}}, `{"thread":"t1","spaceId":"s1","folderId":"f1","parentThreadId":"t0","order":0,"title":"count to ten","state":"running","createdAt":"2026-12-22T12:00:00Z","movingTo":{"folderId":"f2","parentThreadId":"t0","order":0}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(thread.Of(view, tt.info))

			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(data))
		})
	}
}
