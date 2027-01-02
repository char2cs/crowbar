package contribution_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/char2cs/crowbar/api/internal/engine/extension/registry/internal/contribution"
)

type rejection struct {
	name   string
	change func(*contribution.Set)
	key    string
}

func validSet() contribution.Set {
	return contribution.Set{
		Folders: contribution.Folders{
			Owner:       true,
			Rename:      "git.rename",
			Icon:        "git.change-icon",
			IconSources: []contribution.IconSource{{ID: "forge", Label: "GitHub", Icon: "star"}},
			Remove:      "git.remove",
		},
		Decorations: []string{"row.subtitle", "row.badges"},
		Actions: []contribution.Action{
			{
				ID: "git.discard", Surface: "row", Placement: "hover", Label: "Discard", On: "stated", Hold: true,
				Opens: &contribution.Opens{Modal: "discard", OnClose: "git.discard-done", When: "work-at-risk"},
			},
			{ID: "git.lock", Surface: "row", Placement: "menu", Label: "Lock", On: "stated"},
			{ID: "git.sub", Surface: "row", Placement: "menu", Parent: "git.lock", Label: "Sub", On: "stated"},
			{
				ID: "git.import", Surface: "row", Placement: "hover", Label: "Import", On: "stated",
				Opens: &contribution.Opens{NewThread: &contribution.NewThreadOpen{Mode: "import"}},
			},
			{
				ID: "git.add-repo", Surface: "space", Placement: "menu", Label: "Import a Repo", On: "always",
				Input: &contribution.DirectoryInput{Title: "Add repository", Submit: "Add repository"},
				Order: "before:new-folder",
			},
			{
				ID: "git.detach", Surface: "row", Placement: "hover", Label: "Detach", On: "stated",
				Confirm: &contribution.Confirm{Title: "Detach", Body: "Detach it", ConfirmLabel: "Detach"},
			},
		},
		Handlers:    []string{"git.rename", "git.change-icon", "git.remove", "git.discard-done"},
		Slots:       []string{"new-thread.footer"},
		Constraints: []string{"move", "file-write"},
		IDETabs:     []contribution.IDETab{{ID: "review", Title: "Branch review", Icon: "git-pull-request", Entry: "ui/index.html#review", When: "thread"}},
		Views:       []contribution.View{{ID: "board", Entry: "ui/index.html#board", For: "folder"}},
		Sidebars:    []contribution.Sidebar{{ID: "changes", Title: "Changes", Icon: "git-diff", Entry: "ui/index.html#changes"}},
		Modals: []contribution.Modal{
			{ID: "discard", Title: "Discard worktree", Entry: "ui/index.html#discard", Size: "small", Params: []string{"folder"}},
		},
		AttachmentTypes: []contribution.AttachmentType{{ID: "sketch", Title: "Sketch", Icon: "pen", Mime: []string{"image/png"}, Open: "git.rename"}},
		Commands: []contribution.Command{
			{ID: "git.openReview", Title: "Open branch review", When: "thread", Opens: &contribution.Opens{IDETab: "review"}},
			{ID: "git.showChanges", Title: "Show changes", When: "space", Keybinding: "mod+3", Opens: &contribution.Opens{Sidebar: "changes"}},
		},
	}
}

func requireRejections(
	t *testing.T,
	cases []rejection,
) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			set := validSet()
			tc.change(&set)

			err := contribution.Check(set)

			require.ErrorIs(t, err, contribution.ErrRejected)
			var bad contribution.Rejection
			require.ErrorAs(t, err, &bad)
			assert.Equal(t, tc.key, bad.Key)
		})
	}
}

func TestCheck_AcceptsAFullSet(t *testing.T) {
	require.NoError(t, contribution.Check(validSet()))
}

func TestCheck_AcceptsARowItemForPlainThreadsAndItsDialog(t *testing.T) {
	set := validSet()
	set.Actions[1].On = "thread"
	set.Modals[0].Params = []string{"thread", "working"}

	require.NoError(t, contribution.Check(set))
}

func TestCheck_AcceptsAnEmptySet(t *testing.T) {
	require.NoError(t, contribution.Check(contribution.Set{}))
}

func TestCheck_RejectsABadIdentifier(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "action id with space", change: func(s *contribution.Set) { s.Actions[0].ID = "git discard" }, key: "contributes.actions[0].id"},
		{name: "action id empty", change: func(s *contribution.Set) { s.Actions[1].ID = "" }, key: "contributes.actions[1].id"},
	})
}

func TestCheckActions(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "no surface", change: func(s *contribution.Set) { s.Actions[0].Surface = "" }, key: "contributes.actions[0].surface"},
		{name: "unknown surface", change: func(s *contribution.Set) { s.Actions[0].Surface = "toolbar" }, key: "contributes.actions[0].surface"},
		{name: "no placement", change: func(s *contribution.Set) { s.Actions[0].Placement = "" }, key: "contributes.actions[0].placement"},
		{name: "no state rule", change: func(s *contribution.Set) { s.Actions[0].On = "" }, key: "contributes.actions[0].on"},
		{name: "unknown state rule", change: func(s *contribution.Set) { s.Actions[0].On = "never" }, key: "contributes.actions[0].on"},
		{name: "no label", change: func(s *contribution.Set) { s.Actions[1].Label = " " }, key: "contributes.actions[1].label"},
		{name: "duplicate id", change: func(s *contribution.Set) { s.Actions[3].ID = "git.discard" }, key: "contributes.actions"},
		{name: "id repeated by a handler", change: func(s *contribution.Set) { s.Handlers = append(s.Handlers, "git.lock") }, key: "contributes.actions"},
		{name: "parent depth beyond one", change: func(s *contribution.Set) { s.Actions[1].Parent = "git.sub" }, key: "contributes.actions[1].parent"},
		{name: "parent that is missing", change: func(s *contribution.Set) { s.Actions[2].Parent = "git.nothing" }, key: "contributes.actions[2].parent"},
		{name: "parent on another surface", change: func(s *contribution.Set) { s.Actions[2].Surface = "space" }, key: "contributes.actions[2].parent"},
		{name: "parent on a hover item", change: func(s *contribution.Set) { s.Actions[3].Parent = "git.lock" }, key: "contributes.actions[3].parent"},
		{name: "order names no core entry", change: func(s *contribution.Set) { s.Actions[4].Order = "before:nothing" }, key: "contributes.actions[4].order"},
		{name: "order without before", change: func(s *contribution.Set) { s.Actions[4].Order = "after:new-folder" }, key: "contributes.actions[4].order"},
		{name: "order on a row item", change: func(s *contribution.Set) { s.Actions[1].Order = "before:new-folder" }, key: "contributes.actions[1].order"},
		{name: "directory input without submit", change: func(s *contribution.Set) { s.Actions[4].Input.Submit = "" }, key: "contributes.actions[4].input.submit"},
		{name: "confirm without body", change: func(s *contribution.Set) { s.Actions[5].Confirm.Body = "" }, key: "contributes.actions[5].confirm.body"},
		{name: "confirm without label", change: func(s *contribution.Set) { s.Actions[5].Confirm.ConfirmLabel = "" }, key: "contributes.actions[5].confirm.confirm-label"},
	})
}

func TestCheckCommands(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "bad id", change: func(s *contribution.Set) { s.Commands[0].ID = "git open" }, key: "contributes.commands[0].id"},
		{name: "no title", change: func(s *contribution.Set) { s.Commands[0].Title = "" }, key: "contributes.commands[0].title"},
		{name: "unknown when", change: func(s *contribution.Set) { s.Commands[0].When = "window" }, key: "contributes.commands[0].when"},
	})
}

func TestCheckDeclared(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "unknown decoration", change: func(s *contribution.Set) { s.Decorations = []string{"row.glow"} }, key: "contributes.decorations"},
		{name: "repeated decoration", change: func(s *contribution.Set) { s.Decorations = []string{"row.badges", "row.badges"} }, key: "contributes.decorations"},
		{name: "unknown slot", change: func(s *contribution.Set) { s.Slots = []string{"footer"} }, key: "contributes.slots"},
		{name: "unknown constraint", change: func(s *contribution.Set) { s.Constraints = []string{"copy"} }, key: "contributes.constraints"},
	})
}

func TestCheckFolders(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "icon source without label", change: func(s *contribution.Set) { s.Folders.IconSources[0].Label = "" }, key: "contributes.folders.icon-sources[0].label"},
		{name: "icon source without icon", change: func(s *contribution.Set) { s.Folders.IconSources[0].Icon = "" }, key: "contributes.folders.icon-sources[0].icon"},
		{name: "duplicate icon source", change: func(s *contribution.Set) {
			s.Folders.IconSources = append(s.Folders.IconSources, s.Folders.IconSources[0])
		}, key: "contributes.folders.icon-sources"},
	})
}

func TestCheckModals(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "no id", change: func(s *contribution.Set) { s.Modals[0].ID = ""; s.Actions[0].Opens = nil }, key: "contributes.modals[0].id"},
		{name: "no entry", change: func(s *contribution.Set) { s.Modals[0].Entry = "" }, key: "contributes.modals[0].entry"},
		{name: "unknown size", change: func(s *contribution.Set) { s.Modals[0].Size = "huge" }, key: "contributes.modals[0].size"},
		{name: "unknown param", change: func(s *contribution.Set) { s.Modals[0].Params = []string{"file"} }, key: "contributes.modals[0].params"},
		{name: "repeated param", change: func(s *contribution.Set) { s.Modals[0].Params = []string{"folder", "folder"} }, key: "contributes.modals[0].params"},
		{name: "duplicate modal", change: func(s *contribution.Set) { s.Modals = append(s.Modals, s.Modals[0]) }, key: "contributes.modals"},
	})
}

func TestCheckOpens(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "modal that is not declared", change: func(s *contribution.Set) { s.Actions[0].Opens.Modal = "ghost" }, key: "contributes.actions[0].opens.modal"},
		{name: "modal opened from a space item", change: func(s *contribution.Set) {
			s.Actions[4].Opens = &contribution.Opens{Modal: "discard"}
		}, key: "contributes.actions[4].opens.modal"},
		{name: "modal opened from a command", change: func(s *contribution.Set) {
			s.Commands[0].Opens = &contribution.Opens{Modal: "discard"}
		}, key: "contributes.commands[0].opens.modal"},
		{name: "ide tab that is not declared", change: func(s *contribution.Set) { s.Commands[0].Opens.IDETab = "ghost" }, key: "contributes.commands[0].opens.ide-tab"},
		{name: "sidebar that is not declared", change: func(s *contribution.Set) { s.Commands[1].Opens.Sidebar = "ghost" }, key: "contributes.commands[1].opens.sidebar"},
		{name: "unknown new thread mode", change: func(s *contribution.Set) { s.Actions[3].Opens.NewThread.Mode = "fork" }, key: "contributes.actions[3].opens.new-thread.mode"},
		{name: "two targets", change: func(s *contribution.Set) { s.Commands[0].Opens.Sidebar = "changes" }, key: "contributes.commands[0].opens"},
		{name: "no target", change: func(s *contribution.Set) { s.Commands[0].Opens = &contribution.Opens{} }, key: "contributes.commands[0].opens"},
		{name: "on-close without a modal", change: func(s *contribution.Set) { s.Actions[3].Opens.OnClose = "git.discard-done" }, key: "contributes.actions[3].opens"},
		{name: "when other than work-at-risk", change: func(s *contribution.Set) { s.Actions[0].Opens.When = "always" }, key: "contributes.actions[0].opens.when"},
	})
}

func TestCheckPages(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "tab without title", change: func(s *contribution.Set) { s.IDETabs[0].Title = "" }, key: "contributes.ide-tabs[0].title"},
		{name: "tab without entry", change: func(s *contribution.Set) { s.IDETabs[0].Entry = "" }, key: "contributes.ide-tabs[0].entry"},
		{name: "tab with unknown when", change: func(s *contribution.Set) { s.IDETabs[0].When = "space" }, key: "contributes.ide-tabs[0].when"},
		{name: "duplicate tab", change: func(s *contribution.Set) { s.IDETabs = append(s.IDETabs, s.IDETabs[0]) }, key: "contributes.ide-tabs"},
		{name: "view for an unknown kind", change: func(s *contribution.Set) { s.Views[0].For = "space" }, key: "contributes.views[0].for"},
		{name: "view without a kind", change: func(s *contribution.Set) { s.Views[0].For = "" }, key: "contributes.views[0].for"},
		{name: "view without entry", change: func(s *contribution.Set) { s.Views[0].Entry = "" }, key: "contributes.views[0].entry"},
		{name: "two thread views", change: func(s *contribution.Set) {
			s.Views = []contribution.View{
				{ID: "a", Entry: "ui/index.html#a", For: "thread"},
				{ID: "b", Entry: "ui/index.html#b", For: "thread"},
			}
		}, key: "contributes.views"},
		{name: "duplicate view", change: func(s *contribution.Set) { s.Views = append(s.Views, s.Views[0]) }, key: "contributes.views"},
		{name: "sidebar without icon", change: func(s *contribution.Set) { s.Sidebars[0].Icon = "" }, key: "contributes.sidebars[0].icon"},
		{name: "duplicate sidebar", change: func(s *contribution.Set) { s.Sidebars = append(s.Sidebars, s.Sidebars[0]) }, key: "contributes.sidebars"},
	})
}

func TestCheckReferences(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "rename handler not declared", change: func(s *contribution.Set) { s.Folders.Rename = "git.ghost" }, key: "contributes.folders.rename"},
		{name: "icon handler not declared", change: func(s *contribution.Set) { s.Folders.Icon = "git.ghost" }, key: "contributes.folders.icon"},
		{name: "remove handler not declared", change: func(s *contribution.Set) { s.Folders.Remove = "git.ghost" }, key: "contributes.folders.remove"},
		{name: "on-close not declared", change: func(s *contribution.Set) { s.Actions[0].Opens.OnClose = "git.ghost" }, key: "contributes.actions[0].opens.on-close"},
		{name: "attachment open not declared", change: func(s *contribution.Set) { s.AttachmentTypes[0].Open = "git.ghost" }, key: "contributes.attachment-types[0].open"},
		{name: "attachment without id", change: func(s *contribution.Set) { s.AttachmentTypes[0].ID = "" }, key: "contributes.attachment-types[0].id"},
	})
}
