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

func TestCheck_AcceptsAnEmptySet(t *testing.T) {
	require.NoError(t, contribution.Check(contribution.Set{}))
}

func TestCheck_RejectsABadIdentifier(t *testing.T) {
	requireRejections(t, []rejection{
		{name: "action id with space", change: func(s *contribution.Set) { s.Actions[0].ID = "git discard" }, key: "contributes.actions[0].id"},
		{name: "action id empty", change: func(s *contribution.Set) { s.Actions[1].ID = "" }, key: "contributes.actions[1].id"},
	})
}
