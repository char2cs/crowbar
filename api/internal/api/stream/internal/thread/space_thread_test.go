package thread_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/api/stream/internal/thread"
	"github.com/char2cs/crowbar/api/internal/app/model"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
)

func TestSpaceThreadOf(t *testing.T) {
	view := model.TreeThreadView{Thread: "t1", Folder: "f1"}
	tests := []struct {
		name string
		info folder.ThreadInfo
		want string
	}{
		{"the turn starts", folder.ThreadInfo{SpaceID: "s1", Title: "count to ten", State: folder.ThreadRunning, LastTurn: &folder.TurnInfo{ID: "T-1", Status: folder.TurnRunning}}, `{"thread":"t1","spaceId":"s1","folderId":"f1","order":0,"title":"count to ten","state":"running","lastTurn":{"id":"T-1","status":"running"}}`},
		{"the turn ends", folder.ThreadInfo{SpaceID: "s1", Title: "count to ten", State: folder.ThreadReady, LastTurn: &folder.TurnInfo{ID: "T-1", Status: folder.TurnDone, Text: "done"}}, `{"thread":"t1","spaceId":"s1","folderId":"f1","order":0,"title":"count to ten","state":"ready","lastTurn":{"id":"T-1","status":"done","text":"done"}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := json.Marshal(thread.Of(view, tt.info))

			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(data))
		})
	}
}
