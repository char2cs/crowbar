package registry_test

import (
	"context"
	"testing"

	"github.com/char2cs/crowbar/api/internal/domain/extension"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/app/flow/newthread"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

var _ newthread.CreateExtensions = (*registry.Registry)(nil)

type declaresSubmitCase struct {
	name      string
	disabled  bool
	extension extension.ID
	submit    string
	want      bool
}

func TestDeclaresSubmit(t *testing.T) {
	tests := []declaresSubmitCase{
		{name: "an action id", extension: "alpha", submit: "alpha.submit", want: true},
		{name: "a handler id", extension: "alpha", submit: "alpha.handler", want: true},
		{name: "a command id", extension: "alpha", submit: "alpha.command", want: true},
		{name: "an undeclared id", extension: "alpha", submit: "alpha.other"},
		{name: "a disabled extension", disabled: true, extension: "alpha", submit: "alpha.submit"},
		{name: "an unknown extension", extension: "ghost", submit: "alpha.submit"},
	}
	for _, tc := range tests {
		t.Run(tc.name, tc.check)
	}
}

func (c declaresSubmitCase) check(t *testing.T) {
	ctx := context.Background()
	reg := registry.New(newBackend(), newShelf(), newBackend())
	given := offer("alpha")
	given.Entry.Contributions.Actions = []registry.Action{{ID: "alpha.submit", Surface: "row", Placement: "menu", Label: "Submit", On: "always"}}
	given.Entry.Contributions.Handlers = []string{"alpha.handler"}
	given.Entry.Contributions.Commands = []contribution.Command{{ID: "alpha.command", Title: "Command", When: "space"}}
	installed(ctx, t, reg, given)
	if !c.disabled {
		require.NoError(t, reg.Enable(ctx, "alpha"))
	}

	got, err := reg.DeclaresSubmit(ctx, c.extension, c.submit)

	require.NoError(t, err)
	assert.Equal(t, c.want, got)
}
