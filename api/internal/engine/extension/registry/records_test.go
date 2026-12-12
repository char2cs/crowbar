package registry_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	extensionuse "github.com/char2cs/crowbar/api/internal/app/usecase/extension"
	"github.com/char2cs/crowbar/api/internal/app/usecase/permission"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

var (
	_ extensionuse.Records = (*registry.Registry)(nil)
	_ permission.Records   = (*registry.Registry)(nil)
)

type listCase struct {
	name      string
	installed []domain.ExtensionID
}

func TestList(t *testing.T) {
	tests := []listCase{
		{name: "no extension"},
		{name: "every installed extension", installed: []domain.ExtensionID{"alpha", "beta"}},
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

	listed, err := reg.List(ctx)

	require.NoError(t, err)
	var ids []domain.ExtensionID
	for _, held := range listed {
		ids = append(ids, held.ID)
	}
	assert.ElementsMatch(t, c.installed, ids)
}
