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
	"github.com/char2cs/crowbar/api/internal/app/flow/delivery"
	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/app/flow/slot"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/event"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	agentport "github.com/char2cs/crowbar/api/internal/engine/agent/port"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port/store"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

const (
	forge   = "crowbar:forge/hosting"
	forge10 = forge + "@1.0.0"
	forge12 = forge + "@1.2.0"
	forge20 = forge + "@2.0.0"
)

type backend struct {
	rows  map[domain.ExtensionID]registry.Record
	facts []event.Fact
}

func newBackend() *backend {
	return &backend{rows: map[domain.ExtensionID]registry.Record{}}
}

func (b *backend) FindByKey(
	_ context.Context,
	id domain.ExtensionID,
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
	id domain.ExtensionID,
) error {
	delete(b.rows, id)
	return nil
}

func (b *backend) Atomically(
	_ context.Context,
	fn func(tx store.StoreTx[registry.Record, domain.ExtensionID]) error,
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
	id domain.ExtensionID,
) registry.Candidate {
	return registry.Candidate{ID: id, Release: registry.Release{Version: "1.0.0", Digest: "d"}}
}

func offer(
	id domain.ExtensionID,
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

func TestCatalogueMarksUnavailable(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(ctx, t, reg, offer("alpha", forge10))
	before := reg.Catalogue()

	require.NoError(t, reg.Enable(ctx, "alpha"))
	on := reg.Catalogue()
	require.NoError(t, reg.Disable(ctx, "alpha"))
	off := reg.Catalogue()
	require.NoError(t, reg.Remove(ctx, "alpha"))
	gone := reg.Catalogue()

	require.Len(t, before.Interfaces, 1)
	assert.False(t, before.Interfaces[0].Available)
	assert.True(t, on.Interfaces[0].Available)
	assert.Equal(t, []registry.Function{{Name: "pull-request-for"}}, on.Interfaces[0].Functions)
	assert.False(t, off.Interfaces[0].Available)
	assert.Empty(t, gone.Interfaces)
	assert.Less(t, before.Revision, on.Revision)
	assert.Less(t, on.Revision, off.Revision)
}

func TestCatalogueCarriesEventSchemas(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	given := offer("alpha")
	schema := json.RawMessage(`{"type":"object"}`)
	given.Provides = []registry.Interface{{
		Ref:    forge10,
		Events: []registry.Event{{Name: "forge.pr-changed", Schema: schema}},
	}}
	installed(ctx, t, reg, given)

	got := reg.Catalogue().Interfaces

	require.Len(t, got, 1)
	assert.Equal(t, forge, got[0].Interface)
	assert.Equal(t, "1.0.0", got[0].Version)
	assert.Equal(t, []registry.Event{{Name: "forge.pr-changed", Schema: schema}}, got[0].Events)
}

func TestRoute(t *testing.T) {
	tests := []struct {
		name      string
		requested string
		provider  domain.ExtensionID
		code      problem.Code
	}{
		{"compatible minor", forge10, "alpha", ""},
		{"requested minor too new", forge + "@1.3.0", "", problem.NotFound},
		{"other major", forge20, "", problem.NotFound},
		{"unknown interface", "crowbar:none/x@1.0.0", "", problem.NotFound},
		{"malformed", "forge", "", problem.InvalidArgument},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			reg := registry.New(newBackend(), newShelf(), newBackend())
			installed(ctx, t, reg, offer("alpha", forge12))
			require.NoError(t, reg.Enable(ctx, "alpha"))

			got, err := reg.Route(tt.requested)

			requireCode(t, tt.code, err)
			assert.Equal(t, tt.provider, got.Provider)
		})
	}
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

func TestRouteProviderOff(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(ctx, t, reg, offer("alpha", forge12))
	require.NoError(t, reg.Enable(ctx, "alpha"))
	require.NoError(t, reg.Disable(ctx, "alpha"))

	_, err := reg.Route(forge10)

	requireCode(t, problem.Unavailable, err)
	assert.ErrorContains(t, err, "alpha is off")
}

func TestRemoveRefusesWhatIsOn(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(ctx, t, reg, offer("alpha"))
	require.NoError(t, reg.Enable(ctx, "alpha"))

	require.ErrorIs(t, reg.Remove(ctx, "alpha"), registry.ErrStillOn)
}

var _ extui.Presence = (*registry.Registry)(nil)

type displayCase struct {
	name     string
	disabled bool
	id       domain.ExtensionID
	display  string
	enabled  bool
}

func TestDisplay(t *testing.T) {
	tests := []displayCase{
		{name: "an enabled extension", id: "alpha", display: "Alpha", enabled: true},
		{name: "a disabled extension", disabled: true, id: "alpha", display: "Alpha"},
		{name: "an unknown extension", id: "ghost"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c displayCase) check(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(ctx, t, reg, named(offer("alpha"), "Alpha"))
	if !c.disabled {
		require.NoError(t, reg.Enable(ctx, "alpha"))
	}

	name, enabled := reg.Display(c.id)

	assert.Equal(t, c.display, name)
	assert.Equal(t, c.enabled, enabled)
}

func TestOn(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name string
		id   domain.ExtensionID
		prep func(t *testing.T, reg *registry.Registry)
		want bool
	}{
		{"an undeclared extension is off", "ghost", func(
			t *testing.T,
			reg *registry.Registry,
		) {
			t.Helper()
		}, false},
		{"a declared and enabled extension is on", "alpha", func(
			t *testing.T,
			reg *registry.Registry,
		) {
			t.Helper()
			require.NoError(t, reg.Enable(ctx, "alpha"))
		}, true},
		{"a disabled extension is off", "alpha", func(
			t *testing.T,
			reg *registry.Registry,
		) {
			t.Helper()
			require.NoError(t, reg.Enable(ctx, "alpha"))
			require.NoError(t, reg.Disable(ctx, "alpha"))
		}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reg := registry.New(newBackend(), newShelf(), newBackend())
			installed(ctx, t, reg, offer("alpha"))
			tt.prep(t, reg)

			require.Equal(t, tt.want, reg.On(tt.id))
		})
	}
}

func registryDecision() registry.Decision {
	return registry.Decision{Client: "test", At: stamp()}
}

func TestTemplate(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	tests := []struct {
		name     string
		id       domain.ExtensionID
		template string
		declared bool
	}{
		{name: "declared", id: gitID, template: "git", declared: true},
		{name: "another declared", id: gitID, template: "gh", declared: true},
		{name: "undeclared name", id: gitID, template: "rm"},
		{name: "unknown extension", id: "other", template: "git"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			command, declared := e.registry.Template(tt.id, tt.template)

			assert.Equal(t, tt.declared, declared)
			assert.Equal(t, tt.declared, command.Program == tt.template)
		})
	}
}

func TestTemplateCarriesTheDeclaredLimits(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))

	command, _ := e.registry.Template(gitID, "git")

	assert.Contains(t, command.DenyArgs, "--upload-pack")
	assert.Equal(t, []string{"core.quotePath=false"}, command.AllowConfig)
	assert.Equal(t, []string{"GIT_OPTIONAL_LOCKS"}, command.Env)
}

func TestOwnsPanel(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	tests := []struct {
		name  string
		id    domain.ExtensionID
		panel string
		owns  bool
	}{
		{name: "ide tab", id: gitID, panel: "review", owns: true},
		{name: "sidebar", id: gitID, panel: "changes", owns: true},
		{name: "modal is not a panel", id: gitID, panel: "discard"},
		{name: "unknown panel", id: gitID, panel: "elsewhere"},
		{name: "another extension", id: "other", panel: "review"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.owns, e.registry.OwnsPanel(tt.id, tt.panel))
		})
	}
}

func TestEventSchema(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	tests := []struct {
		name     string
		id       domain.ExtensionID
		event    string
		declared bool
	}{
		{name: "own emit", id: gitID, event: "git.review-changed", declared: true},
		{name: "not emitted", id: gitID, event: "git.other"},
		{name: "another extension", id: "other", event: "git.review-changed"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			schema, declared := e.registry.EventSchema(tt.id, tt.event)

			assert.Equal(t, tt.declared, declared)
			assert.Equal(t, tt.declared, string(schema) == baseSchema)
		})
	}
}

func TestInstalledListsDeclaredIDsSorted(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	assert.Empty(t, reg.Installed())

	installed(ctx, t, reg, offer("beta"))
	installed(ctx, t, reg, offer("alpha"))

	assert.Equal(t, []domain.ExtensionID{"alpha", "beta"}, reg.Installed())
	require.NoError(t, reg.Remove(ctx, "alpha"))
	assert.Equal(t, []domain.ExtensionID{"beta"}, reg.Installed())
}

func TestEntry(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	given := offer("alpha")
	given.Entry.Author = "Crowbar"
	installed(ctx, t, reg, given)
	tests := []struct {
		name     string
		id       domain.ExtensionID
		declared bool
		author   string
	}{
		{name: "declared and never enabled", id: "alpha", declared: true, author: "Crowbar"},
		{name: "unknown extension", id: "other"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			entry, declared := reg.Entry(tt.id)

			assert.Equal(t, tt.declared, declared)
			assert.Equal(t, tt.author, entry.Author)
		})
	}
}

func owning(
	id domain.ExtensionID,
	remove string,
) registry.Offer {
	given := named(offer(id), string(id)+" name")
	given.Entry.Contributions.Folders.Owner = true
	given.Entry.Contributions.Folders.Remove = remove
	if remove != "" {
		given.Entry.Contributions.Handlers = []string{remove}
	}
	return given
}

func TestFolderOwners(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	for _, given := range []registry.Offer{owning("zeta", ""), owning("alpha", "alpha.remove"), offer("plain")} {
		installed(ctx, t, e.registry, given)
	}
	require.NoError(t, e.registry.Enable(ctx, "alpha"))

	owners := e.registry.FolderOwners()

	assert.Equal(t, []registry.FolderOwner{
		{ID: gitID, Name: "Git", Enabled: true, Remove: "git.remove"},
		{ID: "alpha", Name: "alpha name", Enabled: true, Remove: "alpha.remove"},
		{ID: "zeta", Name: "zeta name"},
	}, owners)
}

var _ slot.Extensions = (*registry.Registry)(nil)

func footerSlot() []string {
	return []string{"new-thread.footer"}
}

type footersCase struct {
	name   string
	slots  map[domain.ExtensionID][]string
	enable []domain.ExtensionID
	want   []domain.ExtensionID
}

func TestFooters(t *testing.T) {
	tests := []footersCase{
		{
			name:   "enabled extensions declaring the slot in enable order",
			slots:  map[domain.ExtensionID][]string{"alpha": footerSlot(), "beta": footerSlot()},
			enable: []domain.ExtensionID{"beta", "alpha"},
			want:   []domain.ExtensionID{"beta", "alpha"},
		},
		{
			name:   "an extension without the slot",
			slots:  map[domain.ExtensionID][]string{"alpha": nil, "beta": footerSlot()},
			enable: []domain.ExtensionID{"alpha", "beta"},
			want:   []domain.ExtensionID{"beta"},
		},
		{
			name:  "a disabled extension declaring the slot",
			slots: map[domain.ExtensionID][]string{"alpha": footerSlot()},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c footersCase) check(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	for id, slots := range c.slots {
		given := offer(id)
		given.Entry.Contributions.Slots = slots
		installed(ctx, t, reg, given)
	}
	enableAll(ctx, t, reg, c.enable)

	got, err := reg.Footers(ctx)

	require.NoError(t, err)
	assert.Equal(t, c.want, got)
}

var _ agentport.FooterDeclarer = (*registry.Registry)(nil)

func TestDeclaresFooter(t *testing.T) {
	tests := []struct {
		name      string
		slots     []string
		enable    []domain.ExtensionID
		extension domain.ExtensionID
		want      bool
	}{
		{"an enabled extension declaring the slot", []string{"new-thread.footer"}, []domain.ExtensionID{"alpha"}, "alpha", true},
		{"an enabled extension without the slot", nil, []domain.ExtensionID{"alpha"}, "alpha", false},
		{"a disabled extension declaring the slot", []string{"new-thread.footer"}, nil, "alpha", false},
		{"an unknown extension", []string{"new-thread.footer"}, []domain.ExtensionID{"alpha"}, "ghost", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			reg := registry.New(newBackend(), newShelf(), newBackend())
			given := offer("alpha")
			given.Entry.Contributions.Slots = tt.slots
			installed(ctx, t, reg, given)
			enableAll(ctx, t, reg, tt.enable)

			got, err := reg.DeclaresFooter(ctx, tt.extension)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func enableAll(
	ctx context.Context,
	t *testing.T,
	reg *registry.Registry,
	ids []domain.ExtensionID,
) {
	t.Helper()
	for _, id := range ids {
		require.NoError(t, reg.Enable(ctx, id))
	}
}

var _ newthread.CreateExtensions = (*registry.Registry)(nil)

type declaresSubmitCase struct {
	name      string
	disabled  bool
	extension domain.ExtensionID
	submit    string
	want      bool
}

func TestDeclaresSubmit(t *testing.T) {
	tests := []declaresSubmitCase{
		{name: "an action id", extension: "alpha", submit: "alpha.submit", want: true},
		{name: "a handler id", extension: "alpha", submit: "alpha.handler", want: true},
		{name: "a command id", extension: "alpha", submit: "alpha.command", want: true},
		{name: "an undeclared id", extension: "alpha", submit: "alpha.other"},
		{name: "a disabled extension", disabled: true, extension: "alpha", submit: "alpha.submit"},
		{name: "an unknown extension", extension: "ghost", submit: "alpha.submit"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c declaresSubmitCase) check(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	given := offer("alpha")
	given.Entry.Contributions.Actions = []registry.Action{{ID: "alpha.submit", Surface: "row", Placement: "menu", Label: "Submit", On: "always"}}
	given.Entry.Contributions.Handlers = []string{"alpha.handler"}
	given.Entry.Contributions.Commands = []contribution.Command{{ID: "alpha.command", Title: "Command", When: "space"}}
	installed(ctx, t, reg, given)
	if !c.disabled {
		require.NoError(t, reg.Enable(ctx, "alpha"))
	}

	got, err := reg.DeclaresSubmit(ctx, c.extension, c.submit)

	require.NoError(t, err)
	assert.Equal(t, c.want, got)
}

type folderActionsCase struct {
	name     string
	disabled bool
	owner    domain.ExtensionID
	rename   string
	icon     string
	retry    string
	declared bool
}

func TestFolderActions(t *testing.T) {
	tests := []folderActionsCase{
		{name: "the actions an enabled owner declares", owner: gitID, rename: "git.rename", icon: "git.change-icon", retry: "git.retry", declared: true},
		{name: "a disabled owner", disabled: true, owner: gitID},
		{name: "an unknown owner", owner: "other"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c folderActionsCase) check(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	if c.disabled {
		require.NoError(t, e.registry.Disable(context.Background(), gitID))
	}

	rename, renames := e.registry.RenameAction(c.owner)
	icon, icons := e.registry.IconAction(c.owner)
	retry, retries := e.registry.RetryAction(c.owner)

	assert.Equal(t, []string{c.rename, c.icon, c.retry}, []string{rename, icon, retry})
	assert.Equal(t, []bool{c.declared, c.declared, c.declared}, []bool{renames, icons, retries})
}

type heldActionCase struct {
	name     string
	disabled bool
	owner    domain.ExtensionID
	action   string
	want     bool
}

func TestHeldAction(t *testing.T) {
	tests := []heldActionCase{
		{name: "a hold action", owner: gitID, action: "git.discard", want: true},
		{name: "the on-close action of an opening action", owner: gitID, action: "git.discard-done", want: true},
		{name: "a plain action", owner: gitID, action: "git.detach"},
		{name: "an unknown action", owner: gitID, action: "git.nothing"},
		{name: "a disabled extension", disabled: true, owner: gitID, action: "git.discard"},
		{name: "an unknown owner", owner: "other", action: "git.discard"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c heldActionCase) check(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	if c.disabled {
		require.NoError(t, e.registry.Disable(context.Background(), gitID))
	}

	assert.Equal(t, c.want, e.registry.HeldAction(c.owner, c.action))
}

var _ delivery.DeliverRoster = (*registry.Registry)(nil)

type subscribesCase struct {
	name     string
	disabled bool
	id       domain.ExtensionID
	event    event.Name
	want     bool
}

func TestSubscribes(t *testing.T) {
	tests := []subscribesCase{
		{name: "an event the manifest subscribes to", id: gitID, event: event.ThreadCreated, want: true},
		{name: "a signal the manifest subscribes to", id: gitID, event: event.FsChanged, want: true},
		{name: "an event delivered without a subscription", id: gitID, event: event.PermissionGranted, want: true},
		{name: "an event it never subscribed to", id: gitID, event: event.ThreadDeleted},
		{name: "a disabled extension", disabled: true, id: gitID, event: event.ThreadCreated},
		{name: "an unknown extension", id: "other", event: event.ThreadCreated},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c subscribesCase) check(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	if c.disabled {
		require.NoError(t, e.registry.Disable(ctx, gitID))
	}

	got, err := e.registry.Subscribes(ctx, c.id, c.event)

	require.NoError(t, err)
	assert.Equal(t, c.want, got)
}

func TestSubscribingIsTheEnabledExtensions(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	assert.Equal(t, []domain.ExtensionID{gitID}, e.registry.Subscribing())

	require.NoError(t, e.registry.Disable(ctx, gitID))

	assert.Empty(t, e.registry.Subscribing())
}

var _ delivery.WatchOwners = (*registry.Registry)(nil)

type watchIgnoreCase struct {
	name       string
	disabled   bool
	owner      string
	globs      []string
	subscribed bool
}

func TestWatchIgnore(t *testing.T) {
	tests := []watchIgnoreCase{
		{name: "an owner subscribed to fs.changed", owner: "git", globs: []string{".git/objects/**", ".git/logs/**"}, subscribed: true},
		{name: "a disabled owner", disabled: true, owner: "git"},
		{name: "an unknown owner", owner: "other"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c watchIgnoreCase) check(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	if c.disabled {
		require.NoError(t, e.registry.Disable(context.Background(), gitID))
	}

	globs, subscribed := e.registry.WatchIgnore(c.owner)

	assert.Equal(t, c.globs, globs)
	assert.Equal(t, c.subscribed, subscribed)
}
