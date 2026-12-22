package scenario

import (
	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/space"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/history"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/tree"
)

func AddDeletingSpace(
	b *draft.Builder,
) {
	project, home := space.AddProject(b, legacy.Project{Name: "retiring", Deleting: true})
	history.AddChat(b, history.ChatSpec{Workspace: home})
	repo, checkout := space.AddRepo(b, space.RepoSpec{Project: project, Name: "legacy"})
	history.AddChat(b, history.ChatSpec{Workspace: checkout, ParentID: repo.ID})
	space.AddBranch(b, space.Provisioned(project, repo, "feature/retiring"))
}

func AddScratchSpace(
	b *draft.Builder,
) {
	_, home := space.AddProject(b, legacy.Project{Name: "scratch", AvatarHasIcon: true, AvatarVersion: 1})
	history.AddChat(b, history.ChatSpec{Workspace: home})
}

func AddUnplaced(
	b *draft.Builder,
) {
	stray := legacy.Workspace{ID: b.ID("workspace"), Provisioning: legacy.Provisioned}
	history.AddChat(b, history.ChatSpec{Workspace: stray, Tree: tree.Unplaced})
	dropped := b.ID("dropped")
	b.TreeFor(tree.Unplaced).Nodes[dropped] = tree.Node{ID: dropped, Kind: tree.KindWorkspace, Order: b.Order("")}
}
