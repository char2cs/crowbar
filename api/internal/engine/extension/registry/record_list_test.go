package registry_test

import (
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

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
