package contract_test

import (
	"encoding/json"
	"testing"

	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"

	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/require"
)

type testThreadsMoveCase struct {
	name    string
	origin  func(*testing.T) origin.Origin
	thread  thread.ID
	target  string
	arrange func(*threadsRig)
	prepare *string
	values  *string
	want    wittypes.Error
	moves   []rigMove
}

func TestThreadsMove(t *testing.T) {
	prepare := "cut"
	values := `{"branch":"x"}`
	notMovable := wantRefused("only the call's own thread or one this extension created")
	tests := []testThreadsMoveCase{
		{
			name:   "the call's own thread",
			origin: userOrigin, thread: rigThread, target: rigFolderKey,
			moves: []rigMove{{thread: rigThread, key: rigFolderKey}},
		},
		{
			name:    "a thread it created, with a prepare action",
			origin:  agentOrigin,
			target:  rigFolderKey,
			arrange: func(r *threadsRig) { r.created[rigOther] = true },
			prepare: &prepare, values: &values,
			moves: []rigMove{{thread: rigOther, key: rigFolderKey, prepare: "cut", prepareValues: json.RawMessage(values)}},
		},
		{
			name:    "a key its owner will create, with a prepare action",
			origin:  userOrigin,
			thread:  rigThread,
			target:  "wt:/new",
			prepare: &prepare, values: &values,
			moves: []rigMove{{thread: rigThread, key: "wt:/new", prepare: "cut", prepareValues: json.RawMessage(values)}},
		},
		{
			name:   "a thread of someone else",
			origin: userOrigin, target: rigFolderKey,
			arrange: func(r *threadsRig) { r.know(rigOther) },
			want:    notMovable,
		},
		{
			name:   "a thread a handoff names, inside migrate",
			origin: migrateOriginOf, target: rigFolderKey,
			arrange: func(r *threadsRig) { r.handoffs[rigOther] = true },
			moves:   []rigMove{{thread: rigOther, key: rigFolderKey}},
		},
		{
			name:   "a thread a handoff names, outside migrate",
			origin: userOrigin, target: rigFolderKey,
			arrange: func(r *threadsRig) { r.handoffs[rigOther] = true },
			want:    notMovable,
		},
		{
			name:   "an event chain that is not migrate",
			origin: eventOrigin, thread: rigThread, target: rigFolderKey,
			want: wantRefused("agents:start needs a call chain rooted in a user or agent action"),
		},
		{
			name:   "a folder it does not own",
			origin: userOrigin, thread: rigThread, target: "wt:/other",
			want: wittypes.ErrorInvalid{Value: "the folder is not one this extension owns"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsMoveCase) run(t *testing.T) {
	rig := newThreadsRig()
	rig.know(rigThread)
	rig.know(rigOther)
	if tt.arrange != nil {
		tt.arrange(rig)
	}

	result, err := rig.api().Move(rig.ctx(tt.origin(t), tt.thread), movedThread(tt.thread), tt.target, tt.prepare, tt.values)

	require.NoError(t, err)
	require.Equal(t, tt.moves, rig.moves)
	if tt.want != nil {
		require.Equal(t, tt.want, failedWith(t, result))
		return
	}
	require.False(t, result.Failed)
}

func movedThread(
	call thread.ID,
) string {
	if call != "" {
		return string(call)
	}
	return string(rigOther)
}

func TestThreadsMoveReportsAMissingThread(t *testing.T) {
	rig := newThreadsRig()

	result, err := rig.api().Move(rig.ctx(origin.UserOrigin(), ""), string(rigThread), rigFolderKey, nil, nil)

	require.NoError(t, err)
	require.Equal(t, wittypes.ErrorNotFound{Value: "thread " + string(rigThread)}, failedWith(t, result))
	require.Empty(t, rig.moves)
}
