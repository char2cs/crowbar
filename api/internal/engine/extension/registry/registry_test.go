package registry_test

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/extui"
	"github.com/char2cs/crowbar/api/internal/app/access/mcp"
	"github.com/char2cs/crowbar/api/internal/app/flow/delivery"
	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/app/flow/toolset"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	agentport "github.com/char2cs/crowbar/api/internal/engine/agent/port"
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
	rows  map[domainextension.ID]registry.Record
	facts []event.Fact
}

func newBackend() *backend {
	return &backend{rows: map[domainextension.ID]registry.Record{}}
}

func (b *backend) FindByKey(
	_ context.Context,
	id domainextension.ID,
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
	id domainextension.ID,
) error {
	delete(b.rows, id)
	return nil
}

func (b *backend) Atomically(
	_ context.Context,
	fn func(tx store.Tx[registry.Record, domainextension.ID]) error,
) error {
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
	id domainextension.ID,
) registry.Candidate {
	return registry.Candidate{ID: id, Release: registry.Release{Version: "1.0.0", Digest: "d"}}
}

func offer(
	id domainextension.ID,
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
	reg *registry.Registry,
	given registry.Offer,
) {
	t.Helper()
	require.NoError(t, reg.Install(ctx, candidate(given.ID)))
	require.NoError(t, reg.Declare(given))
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
			require.NoError(t, reg.Enable(ctx, "alpha"))

			err := reg.Enable(ctx, "hub")

			requireCode(t, tt.code, err)
			hub, findErr := reg.Find(ctx, "hub")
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
	require.NoError(t, reg.Enable(ctx, "alpha"))
	require.NoError(t, reg.Disable(ctx, "alpha"))

	require.NoError(t, reg.Enable(ctx, "hub"))
	require.NoError(t, reg.Enable(ctx, "hub"))
}

func TestStateChangesEmitExtensionChanged(t *testing.T) {
	ctx := context.Background()
	store := newBackend()
	reg := registry.New(store, newShelf(), store)
	installed(ctx, t, reg, offer("alpha"))

	require.NoError(t, reg.Enable(ctx, "alpha"))
	require.NoError(t, reg.Disable(ctx, "alpha"))
	require.NoError(t, reg.Remove(ctx, "alpha"))

	assert.Equal(t, []string{"off", "idle", "off", "off"}, factStates(t, store.facts))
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

	assert.Empty(t, reg.Contributions().Entries)
	require.NoError(t, reg.Enable(ctx, "alpha"))
	on := reg.Contributions()
	require.NoError(t, reg.Disable(ctx, "alpha"))
	off := reg.Contributions()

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
	require.NoError(t, reg.Enable(ctx, "alpha"))
	require.NoError(t, reg.Disable(ctx, "alpha"))

	assert.Equal(t, given.Entry.Contributions.Settings, reg.Settings("alpha"))
	assert.Equal(t, []string{forge10}, reg.Uses("alpha"))
	require.NoError(t, reg.Remove(ctx, "alpha"))
	assert.Empty(t, reg.Settings("alpha"))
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
			require.NoError(t, reg.Enable(ctx, "alpha"))

			assert.Equal(t, tt.code, problem.CodeOf(reg.Declare(tt.given)))
		})
	}
}

func TestEnableUnknown(t *testing.T) {
	reg := registry.New(newBackend(), newShelf(), newBackend())

	err := reg.Enable(context.Background(), "alpha")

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
			require.NoError(t, reg.Install(ctx, candidate("hub")))

			err := reg.Install(ctx, tt.offered)

			assert.Equal(t, tt.wantErr, err != nil)
			found, findErr := reg.Find(ctx, "hub")
			require.NoError(t, findErr)
			assert.Equal(t, "1.0.0", string(found.Current.Version))
		})
	}
}

func TestRemoveRefusesWhatIsOn(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(ctx, t, reg, offer("alpha"))
	require.NoError(t, reg.Enable(ctx, "alpha"))

	require.ErrorIs(t, reg.Remove(ctx, "alpha"), registry.ErrStillOn)
}

var _ extui.Presence = (*registry.Registry)(nil)

var _ slot.Extensions = (*registry.Registry)(nil)

var _ agentport.FooterDeclarer = (*registry.Registry)(nil)

var _ newthread.CreateExtensions = (*registry.Registry)(nil)

var _ delivery.DeliverRoster = (*registry.Registry)(nil)

var _ delivery.WatchOwners = (*registry.Registry)(nil)

func TestCapabilityNames(t *testing.T) {
	tests := []struct {
		name string
		got  registry.Capability
		want string
	}{
		{name: "process", got: registry.ProcessCapability("git"), want: "process:git"},
		{name: "net", got: registry.NetCapability("example.com"), want: "net:example.com"},
		{name: "use", got: registry.UseCapability("crowbar:forge/hosting"), want: "use:crowbar:forge/hosting"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, string(tt.got))
		})
	}
}

func TestDecodeReadsTheUnpackSpec(t *testing.T) {
	spec, err := registry.Decode(gitManifest(t, "1.0.0", func(text string) string { return text }))

	require.NoError(t, err)
	assert.Equal(t, "git", spec.ID)
	assert.Equal(t, "1.0.0", spec.Version)
	assert.Equal(t, "extension.wasm", spec.Wasm)
	assert.Contains(t, spec.Files, "ui/index.html")
}

func TestDecodeRefusesABadManifest(t *testing.T) {
	_, err := registry.Decode([]byte("manifest: 1\n"))

	require.Error(t, err)
}

func TestReaderReadsTheOfferTheAskAndTheStorageVersion(t *testing.T) {
	e := newEnrolment(t)
	e.pack.version = "1.1.0"

	offer, ask, storage, err := registry.NewReader(e.pack).Read(unpack.Result{ID: gitID, Version: "1.1.0"})

	require.NoError(t, err)
	assert.Equal(t, gitID, offer.ID)
	assert.Equal(t, 1, storage)
	assert.Contains(t, ask.Capabilities, registry.ProcessCapability("glab"))
	assert.Contains(t, ask.Capabilities, registry.NetCapability("avatars.githubusercontent.com"))
	assert.Contains(t, ask.Capabilities, capMCP)
	assert.Len(t, ask.Tools, 8)
	assert.Len(t, offer.Tools, 8)
}

func TestReaderRefusesAnUnreadablePackage(t *testing.T) {
	e := newEnrolment(t)
	e.pack.err = errRead

	_, _, _, err := registry.NewReader(e.pack).Read(unpack.Result{ID: gitID, Version: "1.0.0"})

	require.ErrorIs(t, err, errRead)
}

var _ reconcile.BootOpOwners = (*registry.BootOwners)(nil)

type changed struct {
	revoked  bool
	disabled bool
}

func (c changed) apply(
	ctx context.Context,
	t *testing.T,
	e *enrolment,
) {
	t.Helper()
	if c.revoked {
		require.NoError(t, e.registry.Grants().Revoke(ctx, "git:"+string(capWrite), registryDecision()))
	}
	if c.disabled {
		require.NoError(t, e.registry.Disable(ctx, gitID))
	}
}

type bootOwnersCase struct {
	name string
	changed
	id   extension.ID
	want extension.BootOpStanding
}

func TestBootOwnersStanding(t *testing.T) {
	tests := []bootOwnersCase{
		{name: "an enabled extension with every grant approved", id: gitID, want: extension.BootOpStanding{Name: "Git", On: true, Approved: true}},
		{name: "a grant revoked", changed: changed{revoked: true}, id: gitID, want: extension.BootOpStanding{Name: "Git", On: true}},
		{name: "a disabled extension", changed: changed{disabled: true}, id: gitID, want: extension.BootOpStanding{Name: "Git", Approved: true}},
		{name: "an extension that is not installed", id: "other", want: extension.BootOpStanding{Name: "other"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c bootOwnersCase) check(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	c.apply(ctx, t, e)

	got, err := registry.NewBootOwners(e.registry).Standing(ctx, c.id)

	require.NoError(t, err)
	assert.Equal(t, c.want, got)
}

var _ mcp.ExtcallDirectory = (*registry.CallDirectory)(nil)

const gitDescription = "Branches, worktrees and branch review for your threads."

type callDirectoryCase struct {
	name string
	changed
	id   extension.ID
	want extension.ExtcallStanding
}

func TestCallDirectoryStanding(t *testing.T) {
	tests := []callDirectoryCase{
		{name: "an enabled extension with every grant approved", id: gitID, want: extension.ExtcallStanding{Name: "Git", Description: gitDescription, Enabled: true, Granted: true}},
		{name: "a grant revoked", changed: changed{revoked: true}, id: gitID, want: extension.ExtcallStanding{Name: "Git", Description: gitDescription, Enabled: true}},
		{name: "a disabled extension", changed: changed{disabled: true}, id: gitID, want: extension.ExtcallStanding{Name: "Git", Description: gitDescription, Granted: true}},
		{name: "an extension that is not installed", id: "other", want: extension.ExtcallStanding{Name: "other"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c callDirectoryCase) check(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	c.apply(ctx, t, e)

	got, err := registry.NewCallDirectory(e.registry).Standing(ctx, c.id)

	require.NoError(t, err)
	assert.Equal(t, c.want, got)
}

var _ toolset.Registry = (*registry.ToolServers)(nil)

type toolServersCase struct {
	name string
	changed
	enabled bool
	granted bool
	tools   int
}

func TestToolServersExtensions(t *testing.T) {
	tests := []toolServersCase{
		{name: "an enabled extension with every grant approved", enabled: true, granted: true, tools: 8},
		{name: "a grant revoked", changed: changed{revoked: true}, enabled: true, tools: 8},
		{name: "a disabled extension", changed: changed{disabled: true}, granted: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c toolServersCase) check(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	c.apply(ctx, t, e)

	servers, err := registry.NewToolServers(e.registry).Extensions(ctx)

	require.NoError(t, err)
	require.Len(t, servers, 1)
	assert.Equal(t, gitID.String(), servers[0].ID)
	assert.Equal(t, c.enabled, servers[0].Enabled)
	assert.Equal(t, c.granted, servers[0].Granted)
	assert.Len(t, servers[0].Tools, c.tools)
}

func TestToolServersCarryTheDefinitions(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))

	servers, err := registry.NewToolServers(e.registry).Extensions(ctx)

	require.NoError(t, err)
	assert.Equal(t, "branch_out", servers[0].Tools[0].Name)
	assert.JSONEq(t, baseSchema, string(servers[0].Tools[0].InputSchema))
}

var _ extensionlife.ReconcileRecords = (*registry.RecordList)(nil)

type recordListCase struct {
	name      string
	installed []extension.ID
}

func TestRecordListList(t *testing.T) {
	tests := []recordListCase{
		{name: "no extension"},
		{name: "every installed extension", installed: []extension.ID{"alpha", "beta"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (c recordListCase) check(t *testing.T) {
	ctx := t.Context()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	for _, id := range c.installed {
		installed(ctx, t, reg, offer(id))
	}

	listed, err := registry.NewRecordList(reg).List(ctx)

	require.NoError(t, err)
	var ids []extension.ID
	for _, held := range listed {
		ids = append(ids, held.ID)
	}
	assert.ElementsMatch(t, c.installed, ids)
}

type unreadableRecords struct {
	*backend
}

func (unreadableRecords) FindByKey(
	context.Context,
	extension.ID,
) (
	*registry.Record,
	error,
) {
	return nil, errRead
}

func TestStandingFailsWhenTheRecordCannotBeRead(t *testing.T) {
	reg := registry.New(unreadableRecords{backend: newBackend()}, newShelf(), newBackend())

	_, bootErr := registry.NewBootOwners(reg).Standing(context.Background(), gitID)
	_, callErr := registry.NewCallDirectory(reg).Standing(context.Background(), gitID)

	require.ErrorIs(t, bootErr, errRead)
	require.ErrorIs(t, callErr, errRead)
}
