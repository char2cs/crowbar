package registry_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/access/mcp"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
)

var _ mcp.ExtcallDirectory = (*registry.CallDirectory)(nil)

const gitDescription = "Branches, worktrees and branch review for your threads."

type callDirectoryCase struct {
	name string
	changed
	id   extension.ID
	want extension.ExtcallStanding
}

func TestCallDirectoryStanding(t *testing.T) {
	tests := []callDirectoryCase{
		{name: "an enabled extension with every grant approved", id: gitID, want: extension.ExtcallStanding{Name: "Git", Description: gitDescription, Enabled: true, Granted: true}},
		{name: "a grant revoked", changed: changed{revoked: true}, id: gitID, want: extension.ExtcallStanding{Name: "Git", Description: gitDescription, Enabled: true}},
		{name: "a disabled extension", changed: changed{disabled: true}, id: gitID, want: extension.ExtcallStanding{Name: "Git", Description: gitDescription, Granted: true}},
		{name: "an extension that is not installed", id: "other", want: extension.ExtcallStanding{Name: "other"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c callDirectoryCase) check(t *testing.T) {
	ctx := context.Background()
	e := newEnrolment(t)
	require.NoError(t, e.enroll("1.0.0"))
	c.apply(ctx, t, e)

	got, err := registry.NewCallDirectory(e.registry).Standing(ctx, c.id)

	require.NoError(t, err)
	assert.Equal(t, c.want, got)
}
