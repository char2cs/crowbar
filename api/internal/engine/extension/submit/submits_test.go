package submit_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainsubmit "github.com/char2cs/crowbar/api/internal/domain/extension/submit"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/contract/scope"
	wittypes "github.com/char2cs/crowbar/api/internal/engine/extension/runtime/wit/types"
	"github.com/char2cs/crowbar/api/internal/engine/extension/submit"
)

var _ newthread.SubmitExtensions = submit.NewSubmits(nil, nil)

func TestSubmitsSubmit(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  domainsubmit.Result
	}{
		{name: "a returned folder is the result", value: `{"folder":"worktree-a"}`, want: domainsubmit.Result{Folder: "worktree-a"}},
		{name: "an empty answer returns no folder", value: " ", want: domainsubmit.Result{}},
		{name: "an answer without a folder returns none", value: `{}`, want: domainsubmit.Result{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			host := newHost()
			host.value = tt.value

			got, err := submit.NewSubmits(host, host).Submit(t.Context(), domainsubmit.Call{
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
			assert.Equal(t, event.UserOrigin(), ran.origin)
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

			_, err := submit.NewSubmits(host, host).Submit(t.Context(), domainsubmit.Call{Ext: "demo", Submit: "demo.new-thread", Space: "space-1"})

			require.Error(t, err)
		})
	}
}

type actionCall struct {
	id     extension.ID
	action string
	origin event.Origin
	call   scope.ContextCall
	values string
}

type fakeHost struct {
	scopes      map[string]scope.ContextScope
	scopeFail   error
	value       string
	actionFail  error
	actions     []actionCall
	scopeLookup []string
}

func (h *fakeHost) CallIn(
	_ context.Context,
	spaceID string,
) (
	call scope.ContextCall,
	err error,
) {
	h.scopeLookup = append(h.scopeLookup, spaceID)
	if h.scopeFail != nil {
		return call, h.scopeFail
	}
	call.ContextScope = h.scopes[spaceID]
	return call, nil
}

func (h *fakeHost) Action(
	_ context.Context,
	id extension.ID,
	action string,
	source event.Origin,
	call scope.ContextCall,
	values string,
) (
	result wittypes.ActionResult,
	err error,
) {
	h.actions = append(h.actions, actionCall{id: id, action: action, origin: source, call: call, values: values})
	return wittypes.ActionResult{Value: h.value}, h.actionFail
}

func newHost() *fakeHost {
	return &fakeHost{scopes: map[string]scope.ContextScope{
		"space-1": {SpaceID: "space-1", SpaceRoot: "/spaces/one"},
		"space-2": {SpaceID: "space-2", SpaceRoot: "/spaces/two"},
	}}
}
