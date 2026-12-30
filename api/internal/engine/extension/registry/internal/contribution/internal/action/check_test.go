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
	want   error
}

func TestCheck(t *testing.T) {
	tests := []testCheckCase{
		{"valid", func(*action.Declaration) {}, nil},
		{"bad id", func(a *action.Declaration) { a.ID = "a x" }, check.ErrRejected},
		{"bad surface", func(a *action.Declaration) { a.Surface = "nowhere" }, check.ErrRejected},
		{"bad placement", func(a *action.Declaration) { a.Placement = "float" }, check.ErrRejected},
		{"bad on", func(a *action.Declaration) { a.On = "never" }, check.ErrRejected},
		{"missing label", func(a *action.Declaration) { a.Label = "" }, check.ErrRejected},
		{"the button on the New thread row", func(a *action.Declaration) { a.Surface = "new-thread"; a.Placement = ""; a.Icon = "star" }, nil},
		{"that button with a placement", func(a *action.Declaration) { a.Surface = "new-thread"; a.Icon = "star" }, check.ErrRejected},
		{"that button without an icon", func(a *action.Declaration) { a.Surface = "new-thread"; a.Placement = "" }, check.ErrRejected},
		{"an action opening a command of Crowbar", func(a *action.Declaration) { a.Opens = &open.Contribution{Command: "tabs.openFile"} }, check.ErrRejected},
		{"order on a row", func(a *action.Declaration) { a.Order = "before:rename" }, check.ErrRejected},
		{"order on a space item", func(a *action.Declaration) { a.Surface = "space"; a.Order = "before:rename" }, nil},
		{"order with an unknown core entry", func(a *action.Declaration) { a.Surface = "space"; a.Order = "before:nothing" }, check.ErrRejected},
		{"input without a title", func(a *action.Declaration) { a.Input = &action.DirectoryInput{Submit: "a.go"} }, check.ErrRejected},
		{"confirm without a body", func(a *action.Declaration) { a.Confirm = &action.Confirm{Title: "T", ConfirmLabel: "Go"} }, check.ErrRejected},
		{"hover with a parent", func(a *action.Declaration) { a.Placement = "hover"; a.Parent = "a.root" }, check.ErrRejected},
		{"parent that is not declared", func(a *action.Declaration) { a.Parent = "a.root" }, check.ErrRejected},
		{"modal from a space item", func(a *action.Declaration) {
			a.Surface = "space"
			a.Opens = &open.Contribution{Modal: "m"}
		}, check.ErrRejected},
		{"modal from a row item", func(a *action.Declaration) { a.Opens = &open.Contribution{Modal: "m"} }, nil},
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

	require.ErrorIs(t, err, tt.want)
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
		want     error
	}{
		{"on-close is declared", []string{"a.closed"}, nil},
		{"on-close is not declared", nil, check.ErrRejected},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := action.CheckClose([]action.Declaration{valid(), opening}, tt.declared)

			require.ErrorIs(t, err, tt.want)
		})
	}
}
