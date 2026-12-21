package contract_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/threadview"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type testThreadsGetScopeCase struct {
	name    string
	origin  func(*testing.T) origin.Origin
	thread  thread.ID
	arrange func(*threadsRig)
	want    wittypes.Error
}

func TestThreadsGetScope(t *testing.T) {
	missing := wittypes.ErrorNotFound{Value: "thread " + string(rigThread)}
	tests := []testThreadsGetScopeCase{
		{
			name:    "a thread it created",
			origin:  eventOrigin,
			arrange: func(r *threadsRig) { r.know(rigThread); r.created[rigThread] = true },
		},
		{
			name:    "the call's own thread",
			origin:  userOrigin,
			thread:  rigThread,
			arrange: func(r *threadsRig) { r.know(rigThread) },
		},
		{
			name:    "the call's own thread from a page is out of scope",
			origin:  pageOrigin,
			thread:  rigThread,
			arrange: func(r *threadsRig) { r.know(rigThread) },
			want:    missing,
		},
		{
			name:    "a thread sitting in one of its folders",
			origin:  eventOrigin,
			arrange: func(r *threadsRig) { r.hold(rigFolderKey, threadview.ThreadInfo{ID: rigThread}) },
		},
		{
			name:    "a thread elsewhere",
			origin:  userOrigin,
			arrange: func(r *threadsRig) { r.know(rigThread) },
			want:    missing,
		},
		{name: "a thread that does not exist", origin: userOrigin, arrange: func(*threadsRig) {}, want: wittypes.ErrorNotFound{Value: "thread " + string(rigThread)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsGetScopeCase) run(t *testing.T) {
	rig := newThreadsRig()
	tt.arrange(rig)

	result, err := rig.api().Get(rig.ctx(tt.origin(t), tt.thread), string(rigThread))

	require.NoError(t, err)
	if tt.want != nil {
		require.Equal(t, tt.want, failedWith(t, result))
		return
	}
	require.Equal(t, string(rigThread), result.Ok.Id)
}

func TestThreadsGetNeedsNoGrant(t *testing.T) {
	rig := newThreadsRig()
	rig.grants = map[string]error{}
	rig.know(rigThread)
	rig.created[rigThread] = true

	result, err := rig.api().Get(rig.ctx(origin.User(), ""), string(rigThread))

	require.NoError(t, err)
	require.False(t, result.Failed)
}
