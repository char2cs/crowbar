package delivery_test

import (
	"errors"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

func TestDeliverRelayDeliversFacts(t *testing.T) {
	tests := []struct {
		name string
		fact event.Fact
		want []sentCall
	}{
		{
			name: "a folder fact reaches on-event with its id as the call key",
			fact: event.Fact{ID: "f1", Name: event.FolderChanged, Target: "repo", Space: testSpace, Payload: []byte(`{"a":1}`), Trace: "tr1"},
			want: []sentCall{{id: gitID, eventID: "f1", name: "folder.changed", payload: `{"a":1}`, call: keyed(scoped("f1", "repo", ""))}},
		},
		{
			name: "a member fact carries the member",
			fact: event.Fact{ID: "f2", Name: event.ThreadMoved, Target: "t1", Space: testSpace, Trace: "tr1"},
			want: []sentCall{{id: gitID, eventID: "f2", name: "thread.moved", payload: "{}", call: scoped("f2", "", "t1")}},
		},
		{
			name: "a fact without a space carries no space",
			fact: event.Fact{ID: "f3", Name: event.SettingChanged, Target: "git.key"},
			want: []sentCall{{id: gitID, eventID: "f3", name: "setting.changed", payload: "{}", call: extension.CallContext{IdempotencyKey: "f3"}}},
		},
		{
			name: "a signal is coalesced per target and has no event id",
			fact: event.Fact{Name: event.FsChanged, Target: "repo", Space: testSpace, Trace: "tr1"},
			want: []sentCall{{signal: true, id: gitID, name: "fs.changed", target: "repo", payload: "{}", call: keyed(scoped("", "repo", ""))}},
		},
		{
			name: "a signal without a space is placed in the space of its folder",
			fact: event.Fact{Name: event.FsChanged, Target: "repo", Trace: "tr1"},
			want: []sentCall{{signal: true, id: gitID, name: "fs.changed", target: "repo", payload: "{}", call: keyed(scoped("", "repo", ""))}},
		},
		{
			name: "a host document signal is placed in the folder that holds its path",
			fact: event.Fact{Name: event.FsChanged, Target: "/work/repo/src/main.go", Trace: "tr1"},
			want: []sentCall{{signal: true, id: gitID, name: "fs.changed", target: "repo", payload: "{}", call: keyed(scoped("", "repo", ""))}},
		},
		{
			name: "a signal for a folder no space holds carries no space",
			fact: event.Fact{Name: event.FsChanged, Target: "ghost", Trace: "tr1"},
			want: []sentCall{{signal: true, id: gitID, name: "fs.changed", target: "ghost", payload: "{}", call: unplaced("ghost")}},
		},
		{
			name: "a folder the extension does not own is placed without a key",
			fact: event.Fact{ID: "f5", Name: event.FolderChanged, Target: "mine", Space: testSpace, Trace: "tr1"},
			want: []sentCall{{id: gitID, eventID: "f5", name: "folder.changed", payload: "{}", call: placedAt(scoped("f5", "mine", ""), "/work/mine")}},
		},
		{
			name: "a fact the extension did not subscribe to is not delivered",
			fact: event.Fact{ID: "f4", Name: event.ThreadDeleted, Target: "t1", Space: testSpace},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newDeliverRig()
			require.NoError(t, rig.relay.Start(t.Context()))

			require.NoError(t, rig.bus.subscriptions[gitName].handler(t.Context(), tc.fact))

			assert.Equal(t, tc.want, rig.extensions.sent)
		})
	}
}

func TestDeliverRelayFailuresReachTheBus(t *testing.T) {
	boom := errors.New("boom")
	fact := event.Fact{ID: "f1", Name: event.FolderChanged, Target: "repo", Space: testSpace}
	tests := []struct {
		name  string
		fact  event.Fact
		spoil func(rig deliverRig)
	}{
		{name: "the extension fails", fact: fact, spoil: func(rig deliverRig) { rig.extensions.err = boom }},
		{name: "the roster cannot answer", fact: fact, spoil: func(rig deliverRig) { rig.roster.err = boom }},
		{name: "the space cannot be read", fact: fact, spoil: func(rig deliverRig) { rig.spaces.err = boom }},
		{
			name:  "the spaces cannot be listed for a signal",
			fact:  event.Fact{Name: event.FsChanged, Target: "repo"},
			spoil: func(rig deliverRig) { rig.spaces.err = boom },
		},
		{name: "the folder cannot be read", fact: fact, spoil: func(rig deliverRig) { rig.folders.err = boom }},
		{
			name:  "the fact has no id to key the call",
			fact:  event.Fact{Name: event.FolderChanged, Target: "repo"},
			spoil: func(deliverRig) {},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newDeliverRig()
			require.NoError(t, rig.relay.Start(t.Context()))
			tc.spoil(rig)

			err := rig.bus.subscriptions[gitName].handler(t.Context(), tc.fact)

			require.Error(t, err)
		})
	}
}

func scoped(
	key string,
	folder string,
	member string,
) (
	call extension.CallContext,
) {
	call.SpaceID = testSpace
	call.SpaceRoot = spaceRoot
	call.IdempotencyKey = idempotency.Key(key)
	call.FolderID = folder
	call.ThreadID = thread.ID(member)
	call.TraceID = "tr1"
	return call
}

func placedAt(
	call extension.CallContext,
	cwd string,
) extension.CallContext {
	call.Cwd = cwd
	return call
}

func keyed(
	call extension.CallContext,
) extension.CallContext {
	call = placedAt(call, "/work/repo")
	call.FolderKey = "repo-key"
	return call
}

func unplaced(
	folder string,
) (
	call extension.CallContext,
) {
	call.FolderID = folder
	call.TraceID = "tr1"
	return call
}
