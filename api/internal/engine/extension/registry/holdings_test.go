package registry_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/domain/tool"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/unpack"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

const (
	forge   = "crowbar:forge/hosting"
	forge10 = forge + "@1.0.0"
	forge12 = forge + "@1.2.0"
	forge20 = forge + "@2.0.0"
)

type backend struct {
	rows   map[extension.ID]registry.Record
	facts  []event.Fact
	refuse error
}

func newBackend() *backend {
	return &backend{rows: map[extension.ID]registry.Record{}}
}

func (b *backend) FindByKey(
	_ context.Context,
	id extension.ID,
) (
	*registry.Record,
	error,
) {
	row, ok := b.rows[id]
	if !ok {
		return nil, nil
	}
	return &row, nil
}

func (b *backend) Save(
	_ context.Context,
	item registry.Record,
) error {
	b.rows[item.ID] = item
	return nil
}

func (b *backend) Delete(
	_ context.Context,
	id extension.ID,
) error {
	delete(b.rows, id)
	return nil
}

func (b *backend) Atomically(
	_ context.Context,
	fn func(tx store.Tx[registry.Record, extension.ID]) error,
) error {
	if b.refuse != nil {
		return b.refuse
	}
	return fn(b)
}

func (b *backend) Native() any { return b }

func (b *backend) FindAll(
	_ context.Context,
) (
	[]registry.Record,
	error,
) {
	return slices.Collect(maps.Values(b.rows)), nil
}

func (b *backend) Emit(
	_ context.Context,
	_ any,
	fact event.Fact,
) error {
	b.facts = append(b.facts, fact)
	return nil
}

func candidate(
	id extension.ID,
) registry.Candidate {
	return registry.Candidate{ID: id, Release: registry.Release{Version: "1.0.0", Digest: "d"}}
}

func offer(
	id extension.ID,
	refs ...string,
) registry.Offer {
	provides := make([]registry.Interface, 0, len(refs))
	for _, ref := range refs {
		provides = append(provides, registry.Interface{Ref: ref, Functions: []registry.Function{{Name: "pull-request-for"}}})
	}
	return registry.Offer{ID: id, Provides: provides}
}

func requireCode(
	t *testing.T,
	want problem.Code,
	err error,
) {
	t.Helper()
	if want == "" {
		require.NoError(t, err)
		return
	}
	require.Error(t, err)
	assert.Equal(t, want, problem.CodeOf(err))
}

func installed(
	ctx context.Context,
	t *testing.T,
	reg registry.Registry,
	given registry.Offer,
) {
	t.Helper()
	require.NoError(t, reg.Installing.Install(ctx, candidate(given.ID)))
	require.NoError(t, reg.Installing.Declare(ctx, given))
}

func TestEnableRefusesSecondProviderOfSameMajor(t *testing.T) {
	tests := []struct {
		name    string
		second  string
		code    problem.Code
		desire  string
		mention string
	}{
		{"same major", forge12, problem.Forbidden, "disabled", "alpha"},
		{"other major", forge20, "", "enabled", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			reg := registry.New(newBackend(), newShelf(), newBackend())
			installed(ctx, t, reg, offer("alpha", forge10))
			installed(ctx, t, reg, offer("hub", tt.second))
			require.NoError(t, reg.Powering.Enable(ctx, "alpha"))

			err := reg.Powering.Enable(ctx, "hub")

			requireCode(t, tt.code, err)
			hub, findErr := reg.Records.Find(ctx, "hub")
			require.NoError(t, findErr)
			assert.Equal(t, tt.desire, string(hub.Desired))
			assert.Contains(t, fmt.Sprint(err), tt.mention)
		})
	}
}

func TestEnableAfterProviderDisabled(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(ctx, t, reg, offer("alpha", forge10))
	installed(ctx, t, reg, offer("hub", forge10))
	require.NoError(t, reg.Powering.Enable(ctx, "alpha"))
	require.NoError(t, reg.Powering.Disable(ctx, "alpha"))

	require.NoError(t, reg.Powering.Enable(ctx, "hub"))
	require.NoError(t, reg.Powering.Enable(ctx, "hub"))
}

func TestStateChangesEmitExtensionChanged(t *testing.T) {
	ctx := context.Background()
	stored := newBackend()
	reg := registry.New(stored, newShelf(), stored)
	installed(ctx, t, reg, offer("alpha"))

	require.NoError(t, reg.Powering.Enable(ctx, "alpha"))
	require.NoError(t, reg.Powering.Disable(ctx, "alpha"))
	require.NoError(t, reg.Removing.Remove(ctx, "alpha"))

	assert.Equal(t, []string{"off", "idle", "off", "off"}, factStates(t, stored.facts))
}

func factStates(
	t *testing.T,
	facts []event.Fact,
) (
	states []string,
) {
	t.Helper()
	for _, fact := range facts {
		assert.Equal(t, event.ExtensionChanged, fact.Name)
		var payload struct{ State string }
		require.NoError(t, json.Unmarshal(fact.Payload, &payload))
		states = append(states, payload.State)
	}
	return states
}

func TestContributionsFollowEnablement(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(ctx, t, reg, offer("alpha"))

	assert.Empty(t, reg.Cataloguing.Contributions().Entries)
	require.NoError(t, reg.Powering.Enable(ctx, "alpha"))
	on := reg.Cataloguing.Contributions()
	require.NoError(t, reg.Powering.Disable(ctx, "alpha"))
	off := reg.Cataloguing.Contributions()

	require.Len(t, on.Entries, 1)
	assert.Equal(t, "alpha", on.Entries[0].ID)
	assert.Empty(t, off.Entries)
	assert.Less(t, on.Revision, off.Revision)
}

func TestSettingsAndUsesSurviveDisable(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	given := offer("alpha")
	given.Entry.Contributions.Settings = []registry.Setting{{Key: "git.compact", Type: "boolean", Scope: "global"}}
	given.Uses = []string{forge10}
	installed(ctx, t, reg, given)
	require.NoError(t, reg.Powering.Enable(ctx, "alpha"))
	require.NoError(t, reg.Powering.Disable(ctx, "alpha"))

	assert.Equal(t, given.Entry.Contributions.Settings, reg.Contributing.Settings("alpha"))
	assert.Equal(t, []string{forge10}, reg.Routing.Uses("alpha"))
	require.NoError(t, reg.Removing.Remove(ctx, "alpha"))
	assert.Empty(t, reg.Contributing.Settings("alpha"))
}

func TestDeclareRejects(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name  string
		given registry.Offer
		code  problem.Code
	}{
		{"malformed interface", offer("alpha", "forge"), problem.InvalidArgument},
		{"enabled extension", offer("alpha", forge10), problem.InvalidArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reg := registry.New(newBackend(), newShelf(), newBackend())
			installed(ctx, t, reg, offer("alpha", forge10))
			require.NoError(t, reg.Powering.Enable(ctx, "alpha"))

			assert.Equal(t, tt.code, problem.CodeOf(reg.Installing.Declare(ctx, tt.given)))
		})
	}
}

func TestEnableUnknown(t *testing.T) {
	reg := registry.New(newBackend(), newShelf(), newBackend())

	err := reg.Powering.Enable(context.Background(), "alpha")

	assert.Equal(t, problem.NotFound, problem.CodeOf(err))
}

func TestInstall(t *testing.T) {
	tests := []struct {
		name    string
		offered registry.Candidate
		wantErr bool
	}{
		{"same release", candidate("hub"), false},
		{"other digest", registry.Candidate{ID: "hub", Release: registry.Release{Version: "1.0.0", Digest: "x"}}, true},
		{"newer version", registry.Candidate{ID: "hub", Release: registry.Release{Version: "1.1.0", Digest: "x"}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			reg := registry.New(newBackend(), newShelf(), newBackend())
			require.NoError(t, reg.Installing.Install(ctx, candidate("hub")))

			err := reg.Installing.Install(ctx, tt.offered)

			assert.Equal(t, tt.wantErr, err != nil)
			found, findErr := reg.Records.Find(ctx, "hub")
			require.NoError(t, findErr)
			assert.Equal(t, "1.0.0", string(found.Current.Version))
		})
	}
}

func TestRemoveRefusesWhatIsOn(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(ctx, t, reg, offer("alpha"))
	require.NoError(t, reg.Powering.Enable(ctx, "alpha"))

	require.ErrorIs(t, reg.Removing.Remove(ctx, "alpha"), registry.ErrStillOn)
}

const orderedInterface = "crowbar:order/test"

type ordering struct {
	*enrolment
}

func newOrdering(
	t *testing.T,
) ordering {
	t.Helper()
	return ordering{enrolment: newEnrolment(t)}
}

func ordered(
	id extension.ID,
	major int,
) registry.Offer {
	given := offer(id, fmt.Sprintf("%s@%d.0.0", orderedInterface, major))
	given.Entry.Name = id.String()
	given.Entry.Contributions.Folders.Owner = true
	given.Entry.Contributions.Slots = []string{"new-thread.footer"}
	return given
}

func (o ordering) withTools(
	t *testing.T,
	given registry.Offer,
) (
	tooled registry.Offer,
) {
	t.Helper()
	o.pack.version = "1.1.0"
	bundled, _, _, err := registry.NewReader(o.pack).Read(unpack.Result{ID: gitID, Version: "1.1.0"})
	require.NoError(t, err)
	tooled = given
	tooled.Tools = bundled.Tools
	return tooled
}

func (o ordering) add(
	t *testing.T,
	given registry.Offer,
) {
	t.Helper()
	ctx := context.Background()
	if given.ID == gitID {
		require.NoError(t, o.enroll("1.1.0"))
		return
	}
	require.NoError(t, o.registry.Installing.Install(ctx, candidate(given.ID)))
	require.NoError(t, o.registry.Installing.Declare(ctx, o.withTools(t, given)))
	ask := registry.Ask{Capabilities: []registry.Capability{capMCP}}
	require.NoError(t, o.registry.Approvals.Grants().RegisterBundled(ctx, given.ID, ask, registryDecision()))
	require.NoError(t, o.registry.Powering.Enable(ctx, given.ID))
}

func (o ordering) restart(
	t *testing.T,
	offers []registry.Offer,
) {
	t.Helper()
	ctx := context.Background()
	o.boot()
	require.NoError(t, o.enroll("1.1.0"))
	require.NoError(t, o.registry.Accepting.IdentifyAll(ctx))
	for _, given := range offers {
		require.NoError(t, o.registry.Installing.Declare(ctx, o.withTools(t, given)))
		require.NoError(t, o.registry.Powering.Enable(ctx, given.ID))
	}
}

func (o ordering) lists(
	t *testing.T,
) (
	out map[string][]extension.ID,
) {
	t.Helper()
	ctx := context.Background()
	out = map[string][]extension.ID{"installed": o.registry.Reading.Installed()}
	listed, err := o.registry.Records.List(ctx)
	require.NoError(t, err)
	for _, held := range listed {
		out["records"] = append(out["records"], held.ID)
	}
	offline, err := registry.NewRecordList(o.registry).List(ctx)
	require.NoError(t, err)
	for _, held := range offline {
		out["record list"] = append(out["record list"], held.ID)
	}
	for _, owner := range o.registry.Declared.FolderOwners() {
		out["folder owners"] = append(out["folder owners"], owner.ID)
	}
	for _, entry := range o.registry.Cataloguing.Contributions().Entries {
		out["contributions"] = append(out["contributions"], extension.ID(entry.ID))
	}
	out["subscribing"] = o.registry.Subscriptions.Subscribing()
	servers, err := registry.NewToolServers(o.registry).Extensions(ctx)
	require.NoError(t, err)
	for _, server := range servers {
		out["tool servers"] = append(out["tool servers"], extension.ID(server.ID))
	}
	for _, provided := range o.registry.Routing.Catalogue().Interfaces {
		if provided.Interface == orderedInterface {
			out["providers"] = append(out["providers"], provided.Provider)
		}
	}
	return out
}

func (o ordering) requireOrder(
	t *testing.T,
	want ...extension.ID,
) {
	t.Helper()
	lists := o.lists(t)
	providers := slices.DeleteFunc(slices.Clone(want), func(id extension.ID) bool { return id == gitID })
	assert.Equal(t, providers, lists["providers"], "providers")
	delete(lists, "providers")
	for name, got := range lists {
		assert.Equal(t, want, got, name)
	}
}

type orderCase struct {
	name string
	then func(
		ordering,
		*testing.T,
		[]registry.Offer,
	)
	want []extension.ID
}

func (ordering) untouched(
	*testing.T,
	[]registry.Offer,
) {
}

func (o ordering) updated(
	t *testing.T,
	offers []registry.Offer,
) {
	t.Helper()
	ctx := context.Background()
	next := candidate(offers[1].ID)
	next.Release = registry.Release{Version: "1.1.0", Digest: "e"}
	require.NoError(t, o.registry.Staging.Stage(ctx, next))
	require.NoError(t, o.registry.Accepting.Accept(ctx, next.ID))
	require.NoError(t, o.registry.Installing.Redeclare(ctx, o.withTools(t, offers[1])))
}

func (o ordering) restarted(
	t *testing.T,
	offers []registry.Offer,
) {
	t.Helper()
	o.restart(t, []registry.Offer{offers[1], offers[3], offers[0]})
}

func (o ordering) reinstalled(
	t *testing.T,
	offers []registry.Offer,
) {
	t.Helper()
	ctx := context.Background()
	id := offers[0].ID
	require.NoError(t, o.registry.Powering.Disable(ctx, id))
	require.NoError(t, o.registry.Removing.Remove(ctx, id))
	require.NoError(t, o.registry.Approvals.Grants().Remove(ctx, id))
	o.add(t, offers[0])
}

func (tt orderCase) run(
	t *testing.T,
) {
	offers := []registry.Offer{ordered("c", 1), ordered("a", 2), ordered(gitID, 0), ordered("b", 3)}
	o := newOrdering(t)
	for _, given := range offers {
		o.add(t, given)
	}

	tt.then(o, t, offers)

	o.requireOrder(t, tt.want...)
}

func TestExtensionsKeepInstallOrder(t *testing.T) {
	kept := []extension.ID{gitID, "c", "a", "b"}
	tests := []orderCase{
		{"as installed", ordering.untouched, kept},
		{"after an update", ordering.updated, kept},
		{"after a restart", ordering.restarted, kept},
		{"after a reinstall", ordering.reinstalled, []extension.ID{gitID, "a", "b", "c"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func TestALimitedAgentTakesTheEarliestInstalled(t *testing.T) {
	o := newOrdering(t)
	ids := make([]extension.ID, 0, 16)
	for index := 16; index > 0; index-- {
		ids = append(ids, extension.ID(fmt.Sprintf("t%02d", index)))
	}
	for index, id := range ids[:2] {
		o.add(t, ordered(id, index+1))
	}
	o.add(t, ordered(gitID, 0))
	for index, id := range ids[2:] {
		o.add(t, ordered(id, index+3))
	}

	servers := registry.NewToolServers(o.registry)
	limits := []tool.Limits{{Servers: 16}}

	for _, id := range append([]extension.ID{gitID}, ids...) {
		by, err := servers.LeftOut(context.Background(), id, limits)
		require.NoError(t, err)
		assert.Equal(t, slices.Contains(ids[14:], id), len(by) == 1, id)
	}
}

func TestExtensionsWithoutAPlaceComeInIDOrder(t *testing.T) {
	ctx := context.Background()
	o := newOrdering(t)
	for _, id := range []extension.ID{"zeta", "alpha"} {
		held := registry.Record{ID: id, Desired: "disabled", State: "off", Current: registry.Release{Version: "1.0.0", Digest: "d"}}
		require.NoError(t, o.records.Save(ctx, held))
	}
	require.NoError(t, o.registry.Accepting.IdentifyAll(ctx))
	require.NoError(t, o.registry.Installing.Install(ctx, candidate("delta")))
	require.NoError(t, o.registry.Accepting.Fail(ctx, "bravo", "bad"))
	require.NoError(t, o.registry.Accepting.Fail(ctx, "aaron", "bad"))

	listed, err := o.registry.Records.List(ctx)

	require.NoError(t, err)
	var got []extension.ID
	for _, held := range listed {
		got = append(got, held.ID)
	}
	assert.Equal(t, []extension.ID{"alpha", "zeta", "delta", "aaron", "bravo"}, got)
}

func TestMarkBundled_HoldsForTheRunThoughItCannotBeWritten(t *testing.T) {
	ctx := context.Background()
	stored := newBackend()
	reg := registry.New(stored, newShelf(), stored)
	stored.rows["git"] = registry.Record{ID: "git", Desired: "disabled", State: "off", Current: registry.Release{Version: "1.0.0"}, Sequence: 2}
	stored.rows["demo"] = registry.Record{ID: "demo", Desired: "disabled", State: "off", Current: registry.Release{Version: "1.0.0"}, Sequence: 1}
	full := errors.New("disk full")
	stored.refuse = full
	require.ErrorIs(t, reg.Marking.MarkBundled(ctx, "git"), full)
	stored.refuse = nil

	held, err := reg.Records.Find(ctx, "git")

	require.NoError(t, err)
	assert.True(t, held.Bundled)
	listed, err := reg.Records.List(ctx)
	require.NoError(t, err)
	require.Len(t, listed, 2)
	assert.Equal(t, extension.ID("git"), listed[0].ID)
	assert.True(t, listed[0].Bundled)
	require.ErrorIs(t, reg.Removing.BeginRemoval(ctx, "git"), registry.ErrBundled)
	require.NoError(t, reg.Removing.BeginRemoval(ctx, "demo"))
}
