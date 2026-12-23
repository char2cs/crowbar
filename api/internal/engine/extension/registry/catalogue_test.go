package registry_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/model/verdict"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

type listCase struct {
	name      string
	installed []domainextension.ID
}

func TestList(t *testing.T) {
	tests := []listCase{
		{name: "no extension"},
		{name: "every installed extension", installed: []domainextension.ID{"alpha", "beta"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c listCase) check(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	for _, id := range c.installed {
		installed(ctx, t, reg, offer(id))
	}

	listed, err := reg.Records.List(ctx)

	require.NoError(t, err)
	var ids []domainextension.ID
	for _, held := range listed {
		ids = append(ids, held.ID)
	}
	assert.ElementsMatch(t, c.installed, ids)
}

func TestFailListsAQueueFailureForAnUnknownExtension(t *testing.T) {
	reg := registry.New(newBackend(), newShelf(), newBackend())

	require.NoError(t, reg.Accepting.Fail(t.Context(), "quill", "bad digest"))

	held, err := reg.Records.Find(t.Context(), "quill")
	require.NoError(t, err)
	require.NotNil(t, held)
	assert.Equal(t, "queue-failed", string(held.State))
	assert.Equal(t, "bad digest", held.Reason)
}

func TestFailLeavesAnInstalledExtensionAlone(t *testing.T) {
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(t.Context(), t, reg, offer("quill"))

	require.NoError(t, reg.Accepting.Fail(t.Context(), "quill", "bad digest"))

	held, err := reg.Records.Find(t.Context(), "quill")
	require.NoError(t, err)
	assert.Equal(t, "off", string(held.State))
	assert.Empty(t, held.Reason)
}

func TestGrantsAreTheRegistrys(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))

	require.NoError(t, e.registry.Approvals.Grants().Check(ctx, gitID, capWrite))
	require.ErrorIs(t, e.registry.Approvals.Grants().Check(ctx, gitID, capMCP), verdict.ErrDenied)
	require.NoError(t, e.registry.Approvals.Grants().Revoke(ctx, "git:"+string(capWrite), registryDecision()))
	require.ErrorIs(t, e.registry.Approvals.Grants().Check(ctx, gitID, capWrite), verdict.ErrDenied)
}

func TestHostsAreTheApprovedNetGrants(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))

	hosts, err := e.registry.Contributing.Hosts(ctx, gitID)
	require.NoError(t, err)
	assert.Equal(t, []string{"avatars.githubusercontent.com"}, hosts)

	require.NoError(t, e.registry.Approvals.Grants().Revoke(ctx, "git:net:avatars.githubusercontent.com", registryDecision()))
	hosts, err = e.registry.Contributing.Hosts(ctx, gitID)
	require.NoError(t, err)
	assert.Empty(t, hosts)

	none, err := e.registry.Contributing.Hosts(ctx, "other")
	require.NoError(t, err)
	assert.Empty(t, none)
}

func TestToolsFollowEnablement(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)

	require.NoError(t, e.enroll("1.0.0"))
	tools := e.registry.Cataloguing.Tools(gitID)
	require.Len(t, tools, 8)
	assert.Equal(t, "branch_out", tools[0].Name)
	assert.JSONEq(t, baseSchema, string(tools[0].Schema))
	assert.True(t, tools[5].ReadOnly)

	require.NoError(t, e.registry.Powering.Disable(ctx, gitID))
	assert.Empty(t, e.registry.Cataloguing.Tools(gitID))

	require.NoError(t, e.registry.Powering.Enable(ctx, gitID))
	assert.Len(t, e.registry.Cataloguing.Tools(gitID), 8)

	require.NoError(t, e.registry.Powering.Disable(ctx, gitID))
	assert.Empty(t, e.registry.Cataloguing.Tools(gitID))
}

func (e *enrolment) hermes(
	t *testing.T,
) (
	included bool,
	left bool,
) {
	t.Helper()
	servers := registry.NewToolServers(e.registry)
	listed, err := servers.Extensions(context.Background())
	require.NoError(t, err)
	require.Len(t, listed, 1)
	left, err = servers.LeftOut(context.Background(), gitID)
	require.NoError(t, err)
	return listed[0].Hermes, left
}

func TestCatalogueHermes(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.1.0"))
	on, _ := e.hermes(t)

	require.NoError(t, e.registry.Powering.Disable(ctx, gitID))
	off, leftOff := e.hermes(t)

	assert.True(t, on)
	assert.False(t, off)
	assert.False(t, leftOff)
}

func TestHermesLeavesWhatDoesNotFit(t *testing.T) {
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.1.0"))

	included, left := e.hermes(t)

	assert.True(t, included)
	assert.False(t, left)
}

func registryDecision() registry.Decision {
	return registry.Decision{Client: "test", At: stamp()}
}

func TestCatalogueMarksUnavailable(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(ctx, t, reg, offer("alpha", forge10))
	before := reg.Routing.Catalogue()

	require.NoError(t, reg.Powering.Enable(ctx, "alpha"))
	on := reg.Routing.Catalogue()
	require.NoError(t, reg.Powering.Disable(ctx, "alpha"))
	off := reg.Routing.Catalogue()
	require.NoError(t, reg.Removing.Remove(ctx, "alpha"))
	gone := reg.Routing.Catalogue()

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

	got := reg.Routing.Catalogue().Interfaces

	require.Len(t, got, 1)
	assert.Equal(t, forge, got[0].Interface)
	assert.Equal(t, "1.0.0", got[0].Version)
	assert.Equal(t, []registry.Event{{Name: "forge.pr-changed", Schema: schema}}, got[0].Events)
}

func releaseOf(
	version string,
) registry.Release {
	switch version {
	case "0.9.0":
		return registry.Release{Version: "0.9.0", Digest: "d-0.9.0"}
	case "1.1.0":
		return registry.Release{Version: "1.1.0", Digest: "d-1.1.0"}
	case "2.0.0":
		return registry.Release{Version: "2.0.0", Digest: "d-2.0.0"}
	}
	return registry.Release{Version: "1.0.0", Digest: "d-1.0.0"}
}

func release(
	version string,
) registry.Candidate {
	return registry.Candidate{ID: "hub", Release: releaseOf(version)}
}

func TestDecide(t *testing.T) {
	tests := []struct {
		name    string
		offered registry.Candidate
		want    registry.Outcome
		wantErr bool
	}{
		{"same release", release("1.0.0"), registry.OutcomeAlreadyInstalled, false},
		{"higher version", release("1.1.0"), registry.OutcomeUpdate, false},
		{"lower version", release("0.9.0"), "", true},
		{"same version other digest", registry.Candidate{ID: "hub", Release: registry.Release{Version: "1.0.0", Digest: "x"}}, "", true},
		{"unknown id", registry.Candidate{ID: "other", Release: registry.Release{Version: "1.0.0", Digest: "d-1.0.0"}}, registry.OutcomeInstall, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			reg := registry.New(newBackend(), newShelf(), newBackend())
			require.NoError(t, reg.Installing.Install(ctx, release("1.0.0")))

			got, err := reg.Staging.Decide(ctx, tt.offered)

			assert.Equal(t, tt.wantErr, err != nil)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestStageThenAccept(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	require.NoError(t, reg.Installing.Install(ctx, release("1.0.0")))

	require.NoError(t, reg.Staging.Stage(ctx, release("2.0.0")))
	staged, err := reg.Records.Find(ctx, "hub")
	require.NoError(t, err)
	require.NotNil(t, staged.Staged)
	assert.Equal(t, "1.0.0", staged.Current.Version.String())

	require.NoError(t, reg.Accepting.Accept(ctx, "hub"))
	accepted, err := reg.Records.Find(ctx, "hub")
	require.NoError(t, err)
	assert.Nil(t, accepted.Staged)
	assert.Nil(t, accepted.Previous)
	assert.Equal(t, "2.0.0", accepted.Current.Version.String())
	assert.Zero(t, accepted.StorageVersion)
}

func TestMigrateStoresTheVersionWithTheWrite(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	require.NoError(t, reg.Installing.Install(ctx, release("1.0.0")))
	boom := errors.New("disk")

	require.ErrorIs(t, reg.Accepting.Migrate(ctx, "hub", 3, func(any) error { return boom }), boom)
	kept, err := reg.Records.Find(ctx, "hub")
	require.NoError(t, err)
	assert.Zero(t, kept.StorageVersion)

	require.NoError(t, reg.Accepting.Migrate(ctx, "hub", 3, func(any) error { return nil }))
	stored, err := reg.Records.Find(ctx, "hub")
	require.NoError(t, err)
	assert.Equal(t, 3, stored.StorageVersion)
	require.Error(t, reg.Accepting.Migrate(ctx, "ghost", 3, func(any) error { return nil }))
}

func TestStageRefusesWhatIsNotAnUpdate(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	require.NoError(t, reg.Installing.Install(ctx, release("1.0.0")))

	require.Error(t, reg.Staging.Stage(ctx, release("0.9.0")))
	require.ErrorContains(t, reg.Staging.Stage(ctx, registry.Candidate{ID: "ghost", Release: release("2.0.0").Release}), "ghost")
}

func TestAcceptWithoutStageIsRefused(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	require.NoError(t, reg.Installing.Install(ctx, release("1.0.0")))

	require.Error(t, reg.Accepting.Accept(ctx, "hub"))
}

func TestUnstageKeepsTheCurrentRelease(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	require.NoError(t, reg.Installing.Install(ctx, release("1.0.0")))
	require.NoError(t, reg.Staging.Stage(ctx, release("2.0.0")))

	require.NoError(t, reg.Staging.Unstage(ctx, "hub"))

	back, err := reg.Records.Find(ctx, "hub")
	require.NoError(t, err)
	assert.Nil(t, back.Staged)
	assert.Equal(t, "1.0.0", back.Current.Version.String())
	require.Error(t, reg.Staging.Unstage(ctx, "ghost"))
}

func TestRedeclare(t *testing.T) {
	tests := []struct {
		name  string
		setup func(ctx context.Context, t *testing.T, reg registry.Registry, given registry.Offer)
		want  string
	}{
		{"swaps the live contributions of an enabled extension", installedEnabled, "second"},
		{"only records the offer of an extension that is off", installed, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			reg := registry.New(newBackend(), newShelf(), newBackend())
			tt.setup(ctx, t, reg, named(offer("alpha", forge10), "first"))

			require.NoError(t, reg.Installing.Redeclare(t.Context(), named(offer("alpha", forge12), "second")))

			assert.Equal(t, tt.want, liveName(reg))
			assert.Equal(t, "1.2.0", reg.Routing.Catalogue().Interfaces[0].Version)
			assert.Equal(t, tt.want != "", reg.Routing.Catalogue().Interfaces[0].Available)
		})
	}
}

func TestRedeclareRefusals(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(ctx, t, reg, offer("alpha", forge10))
	installed(ctx, t, reg, offer("hub", forge20))
	require.NoError(t, reg.Powering.Enable(ctx, "alpha"))
	require.NoError(t, reg.Powering.Enable(ctx, "hub"))

	require.Error(t, reg.Installing.Redeclare(t.Context(), offer("alpha", "forge")))
	require.Error(t, reg.Installing.Redeclare(t.Context(), offer("alpha", forge20)))
	assert.Equal(t, "1.0.0", providedBy(reg, "alpha"))
}

func installedEnabled(
	ctx context.Context,
	t *testing.T,
	reg registry.Registry,
	given registry.Offer,
) {
	t.Helper()
	installed(ctx, t, reg, given)
	require.NoError(t, reg.Powering.Enable(ctx, given.ID))
}

func named(
	given registry.Offer,
	name string,
) registry.Offer {
	given.Entry.Name = name
	return given
}

func liveName(
	reg registry.Registry,
) string {
	entries := reg.Cataloguing.Contributions().Entries
	if len(entries) == 0 {
		return ""
	}
	return entries[0].Name
}

func providedBy(
	reg registry.Registry,
	id domainextension.ID,
) string {
	for _, held := range reg.Routing.Catalogue().Interfaces {
		if held.Provider == id {
			return held.Version
		}
	}
	return ""
}

func TestListShowsWhyAnExtensionWasNotLoaded(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	require.NoError(t, reg.Installing.Install(ctx, release("1.0.0")))

	reg.Records.Explain("hub", "extension cannot be read: gone")

	listed, err := reg.Records.List(ctx)
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Equal(t, "extension cannot be read: gone", listed[0].Reason)
	held, err := reg.Records.Find(ctx, "hub")
	require.NoError(t, err)
	assert.Empty(t, held.Reason)
}

func redeclares(
	ctx context.Context,
	reg registry.Registry,
) error {
	return reg.Installing.Redeclare(ctx, offer("quill"))
}

func disables(
	ctx context.Context,
	reg registry.Registry,
) error {
	return reg.Powering.Disable(ctx, "quill")
}

type reasonCase struct {
	name   string
	change func(ctx context.Context, reg registry.Registry) error
}

func TestAReasonIsDroppedOnceTheExtensionChanges(t *testing.T) {
	tests := []reasonCase{
		{name: "declared again", change: redeclares},
		{name: "turned off", change: disables},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func (c reasonCase) check(t *testing.T) {
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(t.Context(), t, reg, offer("quill"))
	reg.Records.Explain("quill", "extension cannot be read: gone")

	require.NoError(t, c.change(t.Context(), reg))

	listed, err := reg.Records.List(t.Context())
	require.NoError(t, err)
	require.Len(t, listed, 1)
	assert.Empty(t, listed[0].Reason)
}
