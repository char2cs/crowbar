package threadhost_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/origin"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

type testThreadsPostCase struct {
	name    string
	origin  func(*testing.T) origin.Origin
	created bool
	failure error
	want    wittypes.Error
	posted  []string
}

func TestThreadsPost(t *testing.T) {
	tests := []testThreadsPostCase{
		{name: "a thread it created, from a user", origin: userOrigin, created: true, posted: []string{"hello"}},
		{name: "a thread it created, from an agent", origin: agentOrigin, created: true, posted: []string{"hello"}},
		{name: "a thread it did not create", origin: userOrigin, want: wantRefused("only threads this extension created")},
		{
			name:    "an event chain",
			origin:  eventOrigin,
			created: true,
			want:    wantRefused("agents:start needs a call chain rooted in a user or agent action"),
		},
		{
			name:    "a port failure",
			origin:  userOrigin,
			created: true,
			failure: assertErr("no runner"),
			want:    wittypes.ErrorFailed{Value: "contract: threads post: no runner"},
			posted:  []string{"hello"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testThreadsPostCase) run(t *testing.T) {
	rig := newThreadsRig()
	rig.created[rigThread] = tt.created
	rig.failure = tt.failure

	result, err := rig.api().Post(rig.ctx(tt.origin(t), ""), string(rigThread), "hello")

	require.NoError(t, err)
	require.Equal(t, tt.posted, rig.posts)
	if tt.want != nil {
		require.Equal(t, tt.want, failedWith(t, result))
		return
	}
	require.False(t, result.Failed)
}
