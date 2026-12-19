package registry_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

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
			require.NoError(t, reg.Install(ctx, release("1.0.0")))

			got, err := reg.Decide(ctx, tt.offered)

			assert.Equal(t, tt.wantErr, err != nil)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestStageThenAccept(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	require.NoError(t, reg.Install(ctx, release("1.0.0")))

	require.NoError(t, reg.Stage(ctx, release("2.0.0")))
	staged, err := reg.Find(ctx, "hub")
	require.NoError(t, err)
	require.NotNil(t, staged.Staged)
	assert.Equal(t, "1.0.0", staged.Current.Version.String())

	require.NoError(t, reg.Accept(ctx, "hub", 3))
	accepted, err := reg.Find(ctx, "hub")
	require.NoError(t, err)
	assert.Nil(t, accepted.Staged)
	assert.Nil(t, accepted.Previous)
	assert.Equal(t, "2.0.0", accepted.Current.Version.String())
	assert.Equal(t, 3, accepted.StorageVersion)
}

func TestStageRefusesWhatIsNotAnUpdate(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	require.NoError(t, reg.Install(ctx, release("1.0.0")))

	require.Error(t, reg.Stage(ctx, release("0.9.0")))
	require.ErrorContains(t, reg.Stage(ctx, registry.Candidate{ID: "ghost", Release: release("2.0.0").Release}), "ghost")
}

func TestAcceptWithoutStageIsRefused(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	require.NoError(t, reg.Install(ctx, release("1.0.0")))

	require.Error(t, reg.Accept(ctx, "hub", 1))
}

func TestUnstageKeepsTheCurrentRelease(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	require.NoError(t, reg.Install(ctx, release("1.0.0")))
	require.NoError(t, reg.Stage(ctx, release("2.0.0")))

	require.NoError(t, reg.Unstage(ctx, "hub"))

	back, err := reg.Find(ctx, "hub")
	require.NoError(t, err)
	assert.Nil(t, back.Staged)
	assert.Equal(t, "1.0.0", back.Current.Version.String())
	require.Error(t, reg.Unstage(ctx, "ghost"))
}

func TestRedeclare(t *testing.T) {
	tests := []struct {
		name  string
		setup func(ctx context.Context, t *testing.T, reg *registry.Registry, given registry.Offer)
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

			require.NoError(t, reg.Redeclare(named(offer("alpha", forge12), "second")))

			assert.Equal(t, tt.want, liveName(reg))
			assert.Equal(t, "1.2.0", reg.Catalogue().Interfaces[0].Version)
			assert.Equal(t, tt.want != "", reg.Catalogue().Interfaces[0].Available)
		})
	}
}

func TestRedeclareRefusals(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(ctx, t, reg, offer("alpha", forge10))
	installed(ctx, t, reg, offer("hub", forge20))
	require.NoError(t, reg.Enable(ctx, "alpha"))
	require.NoError(t, reg.Enable(ctx, "hub"))

	require.Error(t, reg.Redeclare(offer("alpha", "forge")))
	require.Error(t, reg.Redeclare(offer("alpha", forge20)))
	assert.Equal(t, "1.0.0", providedBy(reg, "alpha"))
}

func installedEnabled(
	ctx context.Context,
	t *testing.T,
	reg *registry.Registry,
	given registry.Offer,
) {
	t.Helper()
	installed(ctx, t, reg, given)
	require.NoError(t, reg.Enable(ctx, given.ID))
}

func named(
	given registry.Offer,
	name string,
) registry.Offer {
	given.Entry.Name = name
	return given
}

func liveName(
	reg *registry.Registry,
) string {
	entries := reg.Contributions().Entries
	if len(entries) == 0 {
		return ""
	}
	return entries[0].Name
}

func providedBy(
	reg *registry.Registry,
	id extension.ID,
) string {
	for _, held := range reg.Catalogue().Interfaces {
		if held.Provider == id {
			return held.Version
		}
	}
	return ""
}
