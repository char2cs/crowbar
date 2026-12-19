package extension_test

import (
	"context"
	"testing"

	domainextension "github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/domain/space"
	"github.com/char2cs/crowbar/api/internal/engine/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestPathCover(t *testing.T) {
	ctx := context.Background()
	tests := []struct {
		name       string
		capability registry.Capability
		build      func(*testing.T, registry.Capability) *registry.Registry
		path       string
		want       bool
	}{
		{"read grant inside a space", registry.FSReadCapability, registryApproved, "/spaces/one/repo", true},
		{"read-write grant inside a space", registry.FSReadWriteCapability, registryApproved, "/spaces/two", true},
		{"grant outside every space", registry.FSReadCapability, registryApproved, "/elsewhere/repo", false},
		{"sibling directory sharing a name prefix", registry.FSReadCapability, registryApproved, "/spaces/one-other", false},
		{"grant not approved", registry.FSReadCapability, registryAsking, "/spaces/one/repo", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reg := tt.build(t, tt.capability)
			spaces := openSpaces{spaces: []space.Space{{ID: spaceOne, Root: "/spaces/one"}, {ID: spaceTwo, Root: "/spaces/two"}}}

			got := extension.NewPathCover(reg.Grants(), spaces).CoversPath(ctx, demoID, tt.path)

			require.Equal(t, tt.want, got)
		})
	}
}

func registryAsking(
	t *testing.T,
	capability registry.Capability,
) (
	reg *registry.Registry,
) {
	t.Helper()
	reg = registry.New(
		newMemory(func(item registry.Record) domainextension.ID { return item.ID }),
		newMemory(func(item registry.Book) domainextension.ID { return item.Extension }),
		emitter{},
	)
	require.NoError(t, reg.Grants().Register(context.Background(), demoID, registry.Ask{Capabilities: []registry.Capability{capability}}))
	return reg
}

func registryApproved(
	t *testing.T,
	capability registry.Capability,
) (
	reg *registry.Registry,
) {
	t.Helper()
	reg = registryAsking(t, capability)
	require.NoError(t, reg.Grants().Approve(context.Background(), string(demoID)+":"+string(capability), decision()))
	return reg
}
