package extension_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
)

var _ newthread.SubmitExtensions = (*extension.Submits)(nil)

func TestSubmitsSubmit(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  domain.SubmitResult
	}{
		{name: "a returned folder is the result", value: `{"folder":"worktree-a"}`, want: domain.SubmitResult{Folder: "worktree-a"}},
		{name: "an empty answer returns no folder", value: " ", want: domain.SubmitResult{}},
		{name: "an answer without a folder returns none", value: `{}`, want: domain.SubmitResult{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.guest.value = tt.value

			got, err := extension.NewSubmits(r.ext).Submit(t.Context(), domain.SubmitCall{
				Ext:       demoID,
				Submit:    "demo.new-thread",
				Values:    []byte(`{"branch":"x"}`),
				Space:     spaceOne,
				Folder:    "folder-1",
				OwnerKey:  "repo:/work",
				Thread:    "thread-1",
				Key:       "key-1",
				Operation: "op-1",
			})

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			calls := r.guest.called("action")
			require.Len(t, calls, 1)
			assert.Equal(t, "demo.new-thread", calls[0].args[0])
			assert.JSONEq(t, `{"branch":"x"}`, fmt.Sprint(calls[0].args[2]))
			built, isContext := calls[0].args[1].(wittypes.Context)
			require.True(t, isContext)
			assert.Equal(t, wittypes.OriginUser{}, built.Origin)
			assert.Equal(t, "folder-1", *built.FolderId)
			assert.Equal(t, "repo:/work", *built.FolderKey)
			assert.Equal(t, "thread-1", *built.ThreadId)
			assert.Equal(t, "thread-1", *built.PendingThreadId)
			assert.Equal(t, "key-1", *built.IdempotencyKey)
		})
	}
}

func TestSubmitsSubmit_Refuses(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		failure error
	}{
		{name: "a guest failure", value: "{}", failure: errors.New("guest failed")},
		{name: "an answer that is not json", value: "done"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := newRig(t)
			r.turnOn(t)
			r.guest.value = tt.value
			r.guest.failure = tt.failure

			_, err := extension.NewSubmits(r.ext).Submit(t.Context(), domain.SubmitCall{Ext: demoID, Submit: "demo.new-thread", Space: spaceOne})

			require.Error(t, err)
		})
	}
}
