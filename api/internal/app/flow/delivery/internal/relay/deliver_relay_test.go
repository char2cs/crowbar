package relay_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/delivery/internal/relay"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/folder"
	"github.com/char2cs/crowbar/api/internal/domain/folder/threadview"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/shape"
)

const (
	rosterName = "delivery-roster"
	gitName    = "delivery/git"
	otherName  = "delivery/other"
	gitID      = domainextension.ID("git")
	otherID    = domainextension.ID("other")
	spaceRoot  = "/spaces/s1"
	testSpace  = "s1"
)

type subscription struct {
	done    <-chan struct{}
	handler func(ctx context.Context, fact event.Fact) error
}

type deliverBus struct {
	subscriptions map[string]subscription
	err           error
}

func (b *deliverBus) Follow(
	ctx context.Context,
	subscriber string,
	handler func(ctx context.Context, fact event.Fact) error,
) error {
	if b.err != nil {
		return b.err
	}
	if b.subscriptions == nil {
		b.subscriptions = map[string]subscription{}
	}
	b.subscriptions[subscriber] = subscription{done: ctx.Done(), handler: handler}
	return nil
}

type deliverRoster struct {
	ids  []domainextension.ID
	subs map[domainextension.ID][]event.Name
	err  error
}

func (r *deliverRoster) Subscribing() []domainextension.ID {
	return slices.Clone(r.ids)
}

func (r *deliverRoster) Subscribes(
	_ context.Context,
	id domainextension.ID,
	name event.Name,
) (
	bool,
	error,
) {
	return slices.Contains(r.subs[id], name), r.err
}

type sentCall struct {
	signal  bool
	id      domainextension.ID
	eventID string
	name    string
	target  string
	payload string
	call    shape.CallContext
}

type announcement struct {
	id      domainextension.ID
	eventID string
	name    string
	payload string
}

type deliverExtensions struct {
	sent      []sentCall
	announced []announcement
	err       error
	refused   map[domainextension.ID][]string
	admitErr  error
}

func (e *deliverExtensions) Admits(
	_ context.Context,
	id domainextension.ID,
	name string,
) (
	bool,
	error,
) {
	return !slices.Contains(e.refused[id], name), e.admitErr
}

func (e *deliverExtensions) Announce(
	_ context.Context,
	id domainextension.ID,
	eventID string,
	name string,
	payload string,
) error {
	e.announced = append(e.announced, announcement{id: id, eventID: eventID, name: name, payload: payload})
	return e.err
}

func (e *deliverExtensions) Event(
	_ context.Context,
	id domainextension.ID,
	eventID string,
	name string,
	payload string,
	call shape.CallContext,
) error {
	e.sent = append(e.sent, sentCall{id: id, eventID: eventID, name: name, payload: payload, call: call})
	return e.err
}

func (e *deliverExtensions) Signal(
	_ context.Context,
	id domainextension.ID,
	name string,
	target string,
	payload string,
	call shape.CallContext,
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

type deliverThreads struct {
	held map[thread.ID]threadview.Info
	err  error
}

func (f *deliverThreads) Get(
	_ context.Context,
	id thread.ID,
) (
	threadview.Info,
	error,
) {
	if f.err != nil {
		return threadview.Info{}, f.err
	}
	info, found := f.held[id]
	if !found {
		return threadview.Info{}, problem.ErrNotFound
	}
	return info, nil
}

type deliverFolders struct {
	err error
}

func (f *deliverFolders) Folder(
	_ context.Context,
	spaceID string,
	id string,
) (
	folder.Folder,
	bool,
	error,
) {
	owners := map[string]folder.Owner{
		"repo":      folder.ExtensionOwner(gitID),
		"mine":      folder.UserOwner(),
		"nested":    folder.UserOwner(),
		"deep":      folder.UserOwner(),
		"theirs":    folder.ExtensionOwner(otherID),
		"elsewhere": folder.UserOwner(),
	}
	parents := map[string]string{"nested": "repo", "deep": "nested", "elsewhere": "theirs"}
	owner, known := owners[id]
	held := folder.Folder{ID: id, Space: spaceID, Parent: parents[id], OwnerKey: "repo-key", Path: "/work/" + id}
	return folder.Restore(held, owner, ""), known, f.err
}

func (f *deliverFolders) FolderByPath(
	ctx context.Context,
	spaceID string,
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
	return f.Folder(ctx, spaceID, id)
}

type deliverRig struct {
	bus        *deliverBus
	roster     *deliverRoster
	extensions *deliverExtensions
	spaces     *deliverSpaces
	folders    *deliverFolders
	threads    *deliverThreads
	paths      *deliverPaths
	relay      relay.Relay
}

type deliverPaths struct {
	gone map[string]bool
	err  error
}

func (p *deliverPaths) Exists(
	path string,
) (
	bool,
	error,
) {
	return !p.gone[path], p.err
}

func newDeliverRig() (
	rig deliverRig,
) {
	rig = deliverRig{
		bus: &deliverBus{},
		roster: &deliverRoster{
			ids: []domainextension.ID{gitID},
			subs: map[domainextension.ID][]event.Name{
				gitID:   {event.FolderChanged, event.ThreadMoved, event.FsChanged, event.SettingChanged},
				otherID: {event.FolderChanged},
			},
		},
		extensions: &deliverExtensions{},
		spaces:     &deliverSpaces{},
		folders:    &deliverFolders{},
		threads:    &deliverThreads{held: map[thread.ID]threadview.Info{}},
		paths:      &deliverPaths{gone: map[string]bool{}},
	}
	rig.relay = relay.New(rig.bus, rig.roster, rig.extensions, rig.spaces, rig.folders, rig.threads, rig.paths.Exists)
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

func TestDeliverRelayStart(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name      string
		ids       []domainextension.ID
		busErr    error
		wantNames []string
		wantErr   error
	}{
		{
			name:      "subscribes the roster listener and every subscribing extension",
			ids:       []domainextension.ID{gitID, otherID},
			wantNames: []string{rosterName, gitName, otherName},
		},
		{
			name:      "no extension subscribes",
			wantNames: []string{rosterName},
		},
		{
			name:    "the bus refuses",
			ids:     []domainextension.ID{gitID},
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
			assert.ElementsMatch(t, tc.wantNames, rig.bus.names())
		})
	}
}

func TestDeliverRelayFollowsTheRoster(t *testing.T) {
	tests := []struct {
		name        string
		fact        event.Fact
		ids         []domainextension.ID
		wantRunning []string
		wantStopped []string
	}{
		{
			name:        "extension.activated starts the new subscriber",
			fact:        event.Fact{Name: event.ExtensionActivated, Target: "other"},
			ids:         []domainextension.ID{gitID, otherID},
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
			ids:         []domainextension.ID{otherID},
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
	rig.roster.ids = []domainextension.ID{gitID, otherID}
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
