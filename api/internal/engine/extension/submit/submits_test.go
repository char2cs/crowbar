package submit_test

import (
	"errors"
	"testing"

	extensionsubmit "github.com/char2cs/crowbar/api/internal/domain/extension/submit"
	"github.com/char2cs/crowbar/api/internal/domain/origin"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/submit"
)

var _ newthread.SubmitExtensions = submit.NewSubmits(nil)

func TestSubmitsSubmit(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  extensionsubmit.Result
	}{
		{name: "a returned folder is the result", value: `{"folder":"worktree-a"}`, want: extensionsubmit.Result{Folder: "worktree-a"}},
		{name: "an empty answer returns no folder", value: " ", want: extensionsubmit.Result{}},
		{name: "an answer without a folder returns none", value: `{}`, want: extensionsubmit.Result{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host := newHost()
			host.value = tt.value

			got, err := submit.NewSubmits(host).Submit(t.Context(), extensionsubmit.Call{
				Ext:       "demo",
				Submit:    "demo.new-thread",
				Values:    []byte(`{"branch":"x"}`),
				Space:     "space-1",
				Folder:    "folder-1",
				OwnerKey:  "repo:/work",
				Thread:    "thread-1",
				Key:       "key-1",
				Operation: "op-1",
			})

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			require.Len(t, host.actions, 1)
			ran := host.actions[0]
			assert.Equal(t, "demo.new-thread", ran.action)
			assert.JSONEq(t, `{"branch":"x"}`, ran.values)
			assert.Equal(t, origin.UserOrigin(), ran.origin)
			assert.Equal(t, "/spaces/one", ran.call.SpaceRoot)
			assert.Equal(t, "folder-1", ran.call.FolderID)
			assert.EqualValues(t, "repo:/work", ran.call.FolderKey)
			assert.EqualValues(t, "thread-1", ran.call.ThreadID)
			assert.EqualValues(t, "thread-1", ran.call.PendingThreadID)
			assert.EqualValues(t, "key-1", ran.call.IdempotencyKey)
			assert.Equal(t, "op-1", ran.call.Operation)
		})
	}
}

func TestSubmitsSubmit_Refuses(t *testing.T) {
	tests := []struct {
		name  string
		value string
		edit  func(host *fakeHost)
	}{
		{name: "a guest failure", value: "{}", edit: func(host *fakeHost) { host.actionFail = errors.New("guest failed") }},
		{name: "an answer that is not json", value: "done", edit: func(*fakeHost) {}},
		{name: "an unreadable space", value: "{}", edit: func(host *fakeHost) { host.scopeFail = errors.New("no space") }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host := newHost()
			host.value = tt.value
			tt.edit(host)

			_, err := submit.NewSubmits(host).Submit(t.Context(), extensionsubmit.Call{Ext: "demo", Submit: "demo.new-thread", Space: "space-1"})

			require.Error(t, err)
		})
	}
}
