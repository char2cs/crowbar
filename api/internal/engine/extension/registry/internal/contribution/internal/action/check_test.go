package action_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/action"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/check"
	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution/internal/open"
)

func valid() action.Declaration {
	return action.Declaration{ID: "a.x", Surface: "row", Placement: "menu", Label: "X", On: "always"}
}

type testCheckCase struct {
	name   string
	change func(*action.Declaration)
	bad    bool
}

func TestCheck(t *testing.T) {
	tests := []testCheckCase{
		{"valid", func(*action.Declaration) {}, false},
		{"bad id", func(a *action.Declaration) { a.ID = "a x" }, true},
		{"bad surface", func(a *action.Declaration) { a.Surface = "nowhere" }, true},
		{"bad placement", func(a *action.Declaration) { a.Placement = "float" }, true},
		{"bad on", func(a *action.Declaration) { a.On = "never" }, true},
		{"missing label", func(a *action.Declaration) { a.Label = "" }, true},
		{"order on a row", func(a *action.Declaration) { a.Order = "before:rename" }, true},
		{"order on a space item", func(a *action.Declaration) { a.Surface = "space"; a.Order = "before:rename" }, false},
		{"order with an unknown core entry", func(a *action.Declaration) { a.Surface = "space"; a.Order = "before:nothing" }, true},
		{"input without a title", func(a *action.Declaration) { a.Input = &action.DirectoryInput{Submit: "a.go"} }, true},
		{"confirm without a body", func(a *action.Declaration) { a.Confirm = &action.Confirm{Title: "T", ConfirmLabel: "Go"} }, true},
		{"hover with a parent", func(a *action.Declaration) { a.Placement = "hover"; a.Parent = "a.root" }, true},
		{"parent that is not declared", func(a *action.Declaration) { a.Parent = "a.root" }, true},
		{"modal from a space item", func(a *action.Declaration) {
			a.Surface = "space"
			a.Opens = &open.Contribution{Modal: "m"}
		}, true},
		{"modal from a row item", func(a *action.Declaration) { a.Opens = &open.Contribution{Modal: "m"} }, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.run)
	}
}

func (tt testCheckCase) run(
	t *testing.T,
) {
	declared := valid()
	tt.change(&declared)

	err := action.Check([]action.Declaration{declared}, []string{declared.ID}, open.Targets{Modals: []string{"m"}})

	requireRejection(t, err, tt.bad)
}

func TestCheckAcceptsADeclaredParentMenu(t *testing.T) {
	root := valid()
	root.ID = "a.root"
	child := valid()
	child.Parent = "a.root"

	err := action.Check([]action.Declaration{root, child}, []string{"a.root", "a.x"}, open.Targets{})

	require.NoError(t, err)
}

func TestCheckRejectsADuplicateID(t *testing.T) {
	err := action.Check([]action.Declaration{valid()}, []string{"a.x", "a.x"}, open.Targets{})

	require.ErrorIs(t, err, check.ErrRejected)
}

func TestCheckClose(t *testing.T) {
	opening := valid()
	opening.Opens = &open.Contribution{Modal: "m", OnClose: "a.closed"}
	tests := []struct {
		name     string
		declared []string
		bad      bool
	}{
		{"on-close is declared", []string{"a.closed"}, false},
		{"on-close is not declared", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := action.CheckClose([]action.Declaration{valid(), opening}, tt.declared)

			requireRejection(t, err, tt.bad)
		})
	}
}

func requireRejection(
	t *testing.T,
	err error,
	rejected bool,
) {
	t.Helper()
	if rejected {
		require.ErrorIs(t, err, check.ErrRejected)
		return
	}
	require.NoError(t, err)
}
