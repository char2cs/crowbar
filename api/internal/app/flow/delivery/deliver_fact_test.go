package delivery_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain"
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
			want: []sentCall{{id: gitID, eventID: "f1", name: "folder.changed", payload: `{"a":1}`, call: scoped("f1", "repo", "")}},
		},
		{
			name: "a folder fact carries the owner key of its record",
			fact: event.Fact{ID: "f5", Name: event.FolderChanged, Target: "repo", Space: testSpace, Payload: []byte(`{"ownerKey":"repo:/a"}`), Trace: "tr1"},
			want: []sentCall{{id: gitID, eventID: "f5", name: "folder.changed", payload: `{"ownerKey":"repo:/a"}`, call: keyed(scoped("f5", "repo", ""), "repo:/a")}},
		},
		{
			name: "a thread fact carries the thread",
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
			want: []sentCall{{signal: true, id: gitID, name: "fs.changed", target: "repo", payload: "{}", call: scoped("", "repo", "")}},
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
	thread string,
) (
	call extension.CallContext,
) {
	call.SpaceID = testSpace
	call.SpaceRoot = spaceRoot
	call.IdempotencyKey = domain.IdempotencyKey(key)
	call.FolderID = folder
	call.ThreadID = domain.ThreadID(thread)
	call.TraceID = "tr1"
	return call
}

func keyed(
	call extension.CallContext,
	key string,
) extension.CallContext {
	call.FolderKey = extension.FolderKey(key)
	return call
}
