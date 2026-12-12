package registry_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/extensionlife"
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

var _ extensionlife.ReconcileRecords = (*registry.RecordValues)(nil)

func TestRecordValuesList(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	installed(ctx, t, reg, offer("alpha"))

	values, err := registry.NewRecordValues(reg).List(ctx)

	require.NoError(t, err)
	require.Len(t, values, 1)
	assert.Equal(t, domain.ExtensionID("alpha"), values[0].ID)
}
