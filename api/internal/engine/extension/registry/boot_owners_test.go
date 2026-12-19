package registry_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/reconcile"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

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
