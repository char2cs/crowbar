package delivery_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/delivery"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
)

const (
	rosterName = "delivery-roster"
	gitName    = "delivery/git"
	otherName  = "delivery/other"
	gitID      = domain.ExtensionID("git")
	otherID    = domain.ExtensionID("other")
	spaceRoot  = "/spaces/s1"
	testSpace  = "s1"
)

type subscription struct {
	done    <-chan struct{}
	from    map[string]int64
	handler func(ctx context.Context, fact event.Fact) error
}

type deliverBus struct {
	subscriptions map[string]subscription
	err           error
}

func (b *deliverBus) Subscribe(
	ctx context.Context,
	subscriber string,
	from map[string]int64,
	handler func(ctx context.Context, fact event.Fact) error,
) error {
	if b.err != nil {
		return b.err
	}
	if b.subscriptions == nil {
		b.subscriptions = map[string]subscription{}
	}
	b.subscriptions[subscriber] = subscription{done: ctx.Done(), from: from, handler: handler}
	return nil
}

type deliverRoster struct {
	ids  []domain.ExtensionID
	subs map[domain.ExtensionID][]event.Name
	err  error
}

func (r *deliverRoster) Subscribing() []domain.ExtensionID {
	return slices.Clone(r.ids)
}

func (r *deliverRoster) Subscribes(
	_ context.Context,
	id domain.ExtensionID,
	name event.Name,
) (
	bool,
	error,
) {
	return slices.Contains(r.subs[id], name), r.err
}

type sentCall struct {
	signal  bool
	id      domain.ExtensionID
	eventID string
	name    string
	target  string
	payload string
	call    extension.CallContext
}

type deliverExtensions struct {
	sent []sentCall
	err  error
}

func (e *deliverExtensions) Event(
	_ context.Context,
	id domain.ExtensionID,
	eventID string,
	name string,
	payload string,
	call extension.CallContext,
) error {
	e.sent = append(e.sent, sentCall{id: id, eventID: eventID, name: name, payload: payload, call: call})
	return e.err
}

func (e *deliverExtensions) Signal(
	_ context.Context,
	id domain.ExtensionID,
	name string,
	target string,
	payload string,
	call extension.CallContext,
) error {
	e.sent = append(e.sent, sentCall{signal: true, id: id, name: name, target: target, payload: payload, call: call})
	return e.err
}

type deliverSpaces struct {
	err error
}

func (s *deliverSpaces) Get(
	_ context.Context,
	id string,
) (
	space.Space,
	error,
) {
	return space.Space{ID: id, Root: spaceRoot}, s.err
}

func (s *deliverSpaces) List(
	context.Context,
) (
	[]space.Space,
	error,
) {
	return []space.Space{{ID: testSpace, Root: spaceRoot}}, s.err
}

type deliverFolders struct {
	err error
}

func (f *deliverFolders) Folder(
	_ context.Context,
	space string,
	id string,
) (
	folder.Folder,
	bool,
	error,
) {
	owners := map[string]folder.Owner{"repo": folder.ExtensionOwner(gitID), "mine": folder.UserOwner()}
	owner, known := owners[id]
	return folder.Restore(folder.Folder{ID: id, Space: space, OwnerKey: "repo-key", Path: "/work/" + id}, owner, ""), known, f.err
}

func (f *deliverFolders) FolderByPath(
	ctx context.Context,
	space string,
	path string,
) (
	folder.Folder,
	bool,
	error,
) {
	id, found := strings.CutPrefix(path, "/work/")
	if !found || strings.Contains(id, "/") {
		return folder.Folder{}, false, f.err
	}
	return f.Folder(ctx, space, id)
}

type deliverRig struct {
	bus        *deliverBus
	roster     *deliverRoster
	extensions *deliverExtensions
	spaces     *deliverSpaces
	folders    *deliverFolders
	relay      *delivery.DeliverRelay
}

func newDeliverRig() (
	rig deliverRig,
) {
	rig = deliverRig{
		bus: &deliverBus{},
		roster: &deliverRoster{
			ids: []domain.ExtensionID{gitID},
			subs: map[domain.ExtensionID][]event.Name{
				gitID:   {event.FolderChanged, event.ThreadMoved, event.FsChanged, event.SettingChanged},
				otherID: {event.FolderChanged},
			},
		},
		extensions: &deliverExtensions{},
		spaces:     &deliverSpaces{},
		folders:    &deliverFolders{},
	}
	rig.relay = delivery.NewDeliverRelay(rig.bus, rig.roster, rig.extensions, rig.spaces, rig.folders)
	return rig
}

func (b *deliverBus) names() (
	names []string,
) {
	for name := range b.subscriptions {
		names = append(names, name)
	}
	return names
}

func (b *deliverBus) live(
	name string,
) bool {
	held, subscribed := b.subscriptions[name]
	if !subscribed {
		return false
	}
	select {
	case <-held.done:
		return false
	default:
		return true
	}
}

func (b *deliverBus) fromStart() bool {
	for _, held := range b.subscriptions {
		if len(held.from) != 0 {
			return false
		}
	}
	return true
}

func TestDeliverRelayStart(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name      string
		ids       []domain.ExtensionID
		busErr    error
		wantNames []string
		wantErr   error
	}{
		{
			name:      "subscribes the roster listener and every subscribing extension from the start",
			ids:       []domain.ExtensionID{gitID, otherID},
			wantNames: []string{rosterName, gitName, otherName},
		},
		{
			name:      "no extension subscribes",
			wantNames: []string{rosterName},
		},
		{
			name:    "the bus refuses",
			ids:     []domain.ExtensionID{gitID},
			busErr:  boom,
			wantErr: boom,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newDeliverRig()
			rig.roster.ids = tc.ids
			rig.bus.err = tc.busErr

			err := rig.relay.Start(t.Context())

			require.ErrorIs(t, err, tc.wantErr)
			assert.True(t, rig.bus.fromStart())
			assert.ElementsMatch(t, tc.wantNames, rig.bus.names())
		})
	}
}

func TestDeliverRelayFollowsTheRoster(t *testing.T) {
	tests := []struct {
		name        string
		fact        event.Fact
		ids         []domain.ExtensionID
		wantRunning []string
		wantStopped []string
	}{
		{
			name:        "extension.activated starts the new subscriber",
			fact:        event.Fact{Name: event.ExtensionActivated, Target: "other"},
			ids:         []domain.ExtensionID{gitID, otherID},
			wantRunning: []string{gitName, otherName},
		},
		{
			name:        "extension.changed with the owner off stops its subscription",
			fact:        event.Fact{Name: event.ExtensionChanged, Target: "git"},
			ids:         nil,
			wantStopped: []string{gitName},
		},
		{
			name:        "other facts leave the subscriptions alone",
			fact:        event.Fact{Name: event.FolderChanged, Target: "repo"},
			ids:         []domain.ExtensionID{otherID},
			wantRunning: []string{gitName},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rig := newDeliverRig()
			require.NoError(t, rig.relay.Start(t.Context()))
			rig.roster.ids = tc.ids

			require.NoError(t, rig.bus.subscriptions[rosterName].handler(t.Context(), tc.fact))

			assert.True(t, allLive(rig.bus, tc.wantRunning))
			assert.False(t, anyLive(rig.bus, tc.wantStopped))
		})
	}
}

func TestDeliverRelaySubscribeFailureReachesTheBus(t *testing.T) {
	boom := errors.New("boom")
	rig := newDeliverRig()
	require.NoError(t, rig.relay.Start(t.Context()))
	listen := rig.bus.subscriptions[rosterName].handler
	activated := event.Fact{Name: event.ExtensionActivated, Target: "other"}
	rig.roster.ids = []domain.ExtensionID{gitID, otherID}
	rig.bus.err = boom

	require.ErrorIs(t, listen(t.Context(), activated), boom)
	assert.NotContains(t, rig.bus.subscriptions, otherName)

	rig.bus.err = nil
	require.NoError(t, listen(t.Context(), activated))
	assert.Contains(t, rig.bus.subscriptions, otherName)
}

func allLive(
	bus *deliverBus,
	names []string,
) bool {
	return !slices.ContainsFunc(names, func(name string) bool { return !bus.live(name) })
}

func anyLive(
	bus *deliverBus,
	names []string,
) bool {
	return slices.ContainsFunc(names, bus.live)
}
