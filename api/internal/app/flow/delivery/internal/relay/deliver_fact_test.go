package relay_test

import (
	"errors"
	"fmt"
	"testing"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/idempotency"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/thread"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

func TestDeliverRelayDeliversFacts(t *testing.T) {
	tests := []struct {
		name string
		fact event.Fact
		want []sentCall
	}{
		{
			name: "a folder fact reaches on-event with its id as the call key",
			fact: event.Fact{ID: "f1", Name: event.FolderChanged, Target: "repo", Space: testSpace, Payload: []byte(`{"owner":"git"}`), Trace: "tr1"},
			want: []sentCall{{id: gitID, eventID: "f1", name: "folder.changed", payload: `{"owner":"git"}`, call: keyed(scoped("f1", "repo", ""))}},
		},
		{
			name: "a member fact carries the member",
			fact: event.Fact{ID: "f2", Name: event.ThreadMoved, Target: "t1", Space: testSpace, Trace: "tr1"},
			want: []sentCall{{id: gitID, eventID: "f2", name: "thread.moved", payload: "{}", call: scoped("f2", "", "t1")}},
		},
		{
			name: "an opened thread is delivered in the space of the thread",
			fact: event.Fact{ID: "o1", Name: event.ThreadOpened, Target: "t1", Trace: "tr1"},
			want: []sentCall{{id: gitID, eventID: "o1", name: "thread.opened", payload: "{}", call: scoped("o1", "", "t1")}},
		},
		{
			name: "a closed thread is delivered in the space of the thread",
			fact: event.Fact{ID: "c1", Name: event.ThreadClosed, Target: "t1", Trace: "tr1"},
			want: []sentCall{{id: gitID, eventID: "c1", name: "thread.closed", payload: "{}", call: scoped("c1", "", "t1")}},
		},
		{
			name: "a fact without a space carries no space",
			fact: event.Fact{ID: "f3", Name: event.ExtensionChanged, Target: "git"},
			want: []sentCall{{id: gitID, eventID: "f3", name: "extension.changed", payload: "{}", call: shape.CallContext{IdempotencyKey: "f3"}}},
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
			name: "a file signal no folder owns is not delivered",
			fact: event.Fact{Name: event.FsChanged, Target: "ghost", Trace: "tr1"},
		},
		{
			name: "a folder the extension does not own is placed without a key",
			fact: event.Fact{Name: event.FsChanged, Target: "mine", Space: testSpace, Trace: "tr1"},
			want: []sentCall{{signal: true, id: gitID, name: "fs.changed", target: "mine", payload: "{}", call: placedAt(scoped("", "mine", ""), "/work/mine")}},
		},
		{
			name: "a fact the extension did not subscribe to is not delivered",
			fact: event.Fact{ID: "f4", Name: event.ThreadDeleted, Target: "t1", Space: testSpace},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newDeliverRig()
			rig.roster.subs[gitID] = append(rig.roster.subs[gitID], event.ThreadOpened, event.ThreadClosed, event.ExtensionChanged)
			rig.threads.held["t1"] = threadview.Info{ID: "t1", SpaceID: testSpace, CreatedBy: gitID}
			require.NoError(t, rig.relay.Start(t.Context()))

			require.NoError(t, rig.bus.subscriptions[gitName].handler(t.Context(), tc.fact))

			assert.Equal(t, tc.want, rig.extensions.sent)
		})
	}
}

func TestDeliverRelayDeliversADeletedSpace(t *testing.T) {
	rig := newDeliverRig()
	rig.roster.subs[gitID] = []event.Name{event.SpaceDeleted}
	rig.spaces.err = errors.New("space: not found")
	require.NoError(t, rig.relay.Start(t.Context()))
	fact := event.Fact{ID: "d1", Name: event.SpaceDeleted, Target: testSpace, Space: testSpace, Payload: []byte(`{"root":"/spaces/s1"}`), Trace: "tr1"}

	require.NoError(t, rig.bus.subscriptions[gitName].handler(t.Context(), fact))

	want := sentCall{id: gitID, eventID: "d1", name: "space.deleted", payload: `{"root":"/spaces/s1"}`, call: scoped("d1", "", "")}
	assert.Equal(t, []sentCall{want}, rig.extensions.sent)
}

func TestDeliverRelayFailuresReachTheBus(t *testing.T) {
	boom := errors.New("boom")
	fact := event.Fact{ID: "f1", Name: event.FolderChanged, Target: "repo", Space: testSpace, Payload: []byte(`{"owner":"git"}`)}
	tests := []struct {
		name  string
		fact  event.Fact
		spoil func(rig deliverRig)
	}{
		{name: "the extension fails", fact: fact, spoil: func(rig deliverRig) { rig.extensions.err = boom }},
		{
			name: "the announcement fails",
			fact: event.Fact{ID: "g1", Name: event.PermissionGranted, Target: "git"},
			spoil: func(rig deliverRig) {
				rig.roster.subs[gitID] = []event.Name{event.PermissionGranted}
				rig.extensions.err = boom
			},
		},
		{name: "the grant cannot be read", fact: fact, spoil: func(rig deliverRig) { rig.extensions.admitErr = boom }},
		{name: "the roster cannot answer", fact: fact, spoil: func(rig deliverRig) { rig.roster.err = boom }},
		{name: "the space cannot be read", fact: fact, spoil: func(rig deliverRig) { rig.spaces.err = boom }},
		{
			name:  "the spaces cannot be listed for a signal",
			fact:  event.Fact{Name: event.FsChanged, Target: "repo"},
			spoil: func(rig deliverRig) { rig.spaces.err = boom },
		},
		{
			name:  "a deleted space carries no readable root",
			fact:  event.Fact{ID: "d1", Name: event.SpaceDeleted, Target: testSpace, Space: testSpace, Payload: []byte(`{`)},
			spoil: func(rig deliverRig) { rig.roster.subs[gitID] = []event.Name{event.SpaceDeleted} },
		},
		{name: "the folder cannot be read", fact: fact, spoil: func(rig deliverRig) { rig.folders.err = boom }},
		{
			name:  "a thread fact carries no readable payload",
			fact:  event.Fact{ID: "t1", Name: event.ThreadMoved, Target: "t1", Space: testSpace, Payload: []byte(`{`)},
			spoil: func(deliverRig) {},
		},
		{
			name:  "the thread cannot be read",
			fact:  event.Fact{ID: "t1", Name: event.ThreadMoved, Target: "t1", Space: testSpace},
			spoil: func(rig deliverRig) { rig.threads.err = boom },
		},
		{
			name: "the folder of a thread cannot be read",
			fact: event.Fact{ID: "t1", Name: event.ThreadMoved, Target: "t1", Space: testSpace},
			spoil: func(rig deliverRig) {
				rig.threads.held["t1"] = threadview.Info{ID: "t1", SpaceID: testSpace, FolderID: "repo"}
				rig.folders.err = boom
			},
		},
		{
			name:  "the folder a thread left cannot be read",
			fact:  event.Fact{ID: "t1", Name: event.ThreadMoved, Target: "t1", Space: testSpace, Payload: []byte(`{"from":"repo"}`)},
			spoil: func(rig deliverRig) { rig.folders.err = boom },
		},
		{
			name:  "the fact has no id to key the call",
			fact:  event.Fact{Name: event.FolderChanged, Target: "repo", Payload: []byte(`{"owner":"git"}`)},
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

func TestDeliverRelayAnnouncesAnApprovalToItsExtensionOnly(t *testing.T) {
	granted := event.Fact{ID: "g1", Name: event.PermissionGranted, Target: "git", Payload: []byte(`{"extension":"git"}`)}
	tests := []struct {
		name       string
		subscriber string
		want       []announcement
	}{
		{name: "the extension that was granted", subscriber: gitName, want: []announcement{
			{id: gitID, eventID: "g1", name: "permission.granted", payload: `{"extension":"git"}`},
		}},
		{name: "another subscriber", subscriber: otherName},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newDeliverRig()
			rig.roster.ids = []domainextension.ID{gitID, otherID}
			rig.roster.subs[gitID] = []event.Name{event.PermissionGranted}
			rig.roster.subs[otherID] = []event.Name{event.PermissionGranted}
			require.NoError(t, rig.relay.Start(t.Context()))

			require.NoError(t, rig.bus.subscriptions[tc.subscriber].handler(t.Context(), granted))

			assert.Equal(t, tc.want, rig.extensions.announced)
			assert.Empty(t, rig.extensions.sent)
		})
	}
}

func TestDeliverRelayAcksAFactOfAGoneSpace(t *testing.T) {
	gone := fmt.Errorf("space: %w", problem.ErrNotFound)
	tests := []struct {
		name string
		fact event.Fact
	}{
		{name: "a folder fact", fact: event.Fact{ID: "f1", Name: event.FolderChanged, Target: "repo", Space: testSpace, Payload: []byte(`{"owner":"git"}`)}},
		{name: "a thread fact", fact: event.Fact{ID: "f2", Name: event.ThreadMoved, Target: "t1", Space: testSpace}},
		{name: "a signal", fact: event.Fact{Name: event.FsChanged, Target: "repo", Space: testSpace}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newDeliverRig()
			rig.spaces.err = gone
			rig.threads.held["t1"] = threadview.Info{ID: "t1", SpaceID: testSpace, CreatedBy: gitID}
			require.NoError(t, rig.relay.Start(t.Context()))

			require.NoError(t, rig.bus.subscriptions[gitName].handler(t.Context(), tc.fact))

			assert.Empty(t, rig.extensions.sent)
		})
	}
}

func TestDeliverRelayAnnouncesAGlobalSetting(t *testing.T) {
	payload := []byte(`{"key":"git.compactGitStatusBadges"}`)
	global := event.Fact{ID: "s1", Name: event.SettingChanged, Target: "git.compactGitStatusBadges", Payload: payload}
	spaced := global
	spaced.Space, spaced.Trace = testSpace, "tr1"
	tests := []struct {
		name       string
		subscriber string
		fact       event.Fact
		announced  []announcement
		sent       []sentCall
	}{
		{
			name:       "a global setting goes once to every open space of its extension",
			subscriber: gitName,
			fact:       global,
			announced:  []announcement{{id: gitID, eventID: "s1", name: "setting.changed", payload: string(payload)}},
		},
		{name: "a global setting of another is not announced", subscriber: otherName, fact: global},
		{
			name:       "a space setting is one event",
			subscriber: gitName,
			fact:       spaced,
			sent:       []sentCall{{id: gitID, eventID: "s1", name: "setting.changed", payload: string(payload), call: scoped("s1", "", "")}},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newDeliverRig()
			rig.roster.ids = []domainextension.ID{gitID, otherID}
			rig.roster.subs[otherID] = []event.Name{event.SettingChanged}
			require.NoError(t, rig.relay.Start(t.Context()))

			require.NoError(t, rig.bus.subscriptions[tc.subscriber].handler(t.Context(), tc.fact))

			assert.Equal(t, tc.announced, rig.extensions.announced)
			assert.Equal(t, tc.sent, rig.extensions.sent)
		})
	}
}

type admissionCase struct {
	name    string
	fact    event.Fact
	refused []string
	sent    int
}

func TestDeliverRelaySendsOnlyWhatIsAdmitted(t *testing.T) {
	foreign := event.Fact{ID: "p1", Name: "forge.pr-changed", Target: "x", Trace: "tr1"}
	granted := event.Fact{ID: "g1", Name: event.PermissionGranted, Target: "git"}
	signal := event.Fact{Name: event.FsChanged, Target: "repo", Space: testSpace}
	tests := []admissionCase{
		{name: "an admitted event is sent", fact: foreign, sent: 1},
		{name: "an event not admitted is acked and dropped", fact: foreign, refused: []string{"forge.pr-changed"}},
		{name: "a signal not admitted is dropped", fact: signal, refused: []string{"fs.changed"}},
		{name: "an approval not admitted is not announced", fact: granted, refused: []string{"permission.granted"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c admissionCase) check(t *testing.T) {
	rig := newDeliverRig()
	rig.roster.subs[gitID] = []event.Name{c.fact.Name}
	rig.extensions.refused = map[domainextension.ID][]string{gitID: c.refused}
	require.NoError(t, rig.relay.Start(t.Context()))

	require.NoError(t, rig.bus.subscriptions[gitName].handler(t.Context(), c.fact))

	assert.Len(t, rig.extensions.sent, c.sent)
	assert.Empty(t, rig.extensions.announced)
}

func scoped(
	key string,
	folder string,
	member string,
) (
	call shape.CallContext,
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
	call shape.CallContext,
	cwd string,
) shape.CallContext {
	call.Cwd = cwd
	return call
}

func keyed(
	call shape.CallContext,
) shape.CallContext {
	call = placedAt(call, "/work/repo")
	call.FolderKey = "repo-key"
	return call
}

func TestDeliverRelayDoesNotFailOverAFolderThatIsGone(t *testing.T) {
	boom := errors.New("process: resolve working directory: not found")
	signal := event.Fact{Name: event.FsChanged, Target: "repo", Space: testSpace}
	change := event.Fact{ID: "f1", Name: event.FolderChanged, Target: "repo", Space: testSpace, Payload: []byte(`{"owner":"git"}`)}
	tests := []struct {
		name    string
		fact    event.Fact
		spoil   func(rig deliverRig)
		wantErr bool
	}{
		{name: "a folder event is redelivered even so", fact: change, spoil: func(rig deliverRig) { rig.paths.gone["/work/repo"] = true }, wantErr: true},
		{name: "the folder of the signal is gone", fact: signal, spoil: func(rig deliverRig) { rig.paths.gone["/work/repo"] = true }},
		{name: "the folder of the signal is there", fact: signal, spoil: func(deliverRig) {}, wantErr: true},
		{name: "the folder cannot be looked for", fact: signal, spoil: func(rig deliverRig) { rig.paths.err = errors.New("io") }, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newDeliverRig()
			rig.extensions.err = boom
			require.NoError(t, rig.relay.Start(t.Context()))
			tc.spoil(rig)

			err := rig.bus.subscriptions[gitName].handler(t.Context(), tc.fact)

			require.Equal(t, tc.wantErr, err != nil, "%v", err)
			assert.Len(t, rig.extensions.sent, 1)
		})
	}
}
