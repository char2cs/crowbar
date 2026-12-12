package registry_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

var _ extensionlife.ReconcileRecords = (*registry.RecordList)(nil)

type recordListCase struct {
	name      string
	installed []domain.ExtensionID
}

func TestRecordListList(t *testing.T) {
	tests := []recordListCase{
		{name: "no extension"},
		{name: "every installed extension", installed: []domain.ExtensionID{"alpha", "beta"}},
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
	var ids []domain.ExtensionID
	for _, held := range listed {
		ids = append(ids, held.ID)
	}
	assert.ElementsMatch(t, c.installed, ids)
}
