package permission_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

func TestListMapsEveryGrant(t *testing.T) {
	t.Parallel()
	held := &fake{grants: map[extension.ID][]registry.Grant{
		"demo": {
			{Extension: "demo", Capability: "process:ls", State: "approved", Basis: "turn-on", Decision: registry.Decision{Client: "app", At: moment()}},
			{Extension: "demo", Capability: "net:example.com", State: "revoked"},
			{Extension: "demo", Capability: "secret", State: "needs-approval"},
		},
	}}

	views, err := newApprovals(held).List(context.Background())

	require.NoError(t, err)
	require.Len(t, views, 3)
	assert.Equal(t, "demo", views[0].Extension)
	assert.Equal(t, "process:ls", views[0].Capability)
	assert.Equal(t, "approved", views[0].State)
	assert.Equal(t, "turn-on", views[0].Basis)
	assert.Equal(t, "app", views[0].Client)
	assert.Equal(t, moment(), views[0].DecidedAt)
	assert.Equal(t, "needs-approval", views[1].State)
	assert.Equal(t, "needs-approval", views[2].State)
}
