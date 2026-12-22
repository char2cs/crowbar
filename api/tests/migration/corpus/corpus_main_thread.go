package corpus

import (
	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/history"

	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/tree"
)

func addCheckoutThreads(
	b *draft.Builder,
	project legacy.Project,
	repo legacy.Repository,
	checkout legacy.Workspace,
) {
	first := history.AddChat(b, history.ChatSpec{Workspace: checkout, ParentID: repo.ID})
	history.AddChat(b, history.ChatSpec{Workspace: checkout, ParentID: first.ID})
	history.AddChat(b, history.ChatSpec{Workspace: checkout, ParentID: repo.ID, Attachment: true})
	history.AddChat(b, history.ChatSpec{Workspace: checkout, ParentID: repo.ID, Relay: true, Provider: "hermes"})
	history.AddTerminalThread(b, project, repo, checkout)

	folder := addRepoFolder(b, project, repo, "Scratch", repo.ID)
	history.AddChat(b, history.ChatSpec{Workspace: checkout, ParentID: folder})

	target, _ := addBranch(b, addProvisioned(project, repo, "feature/target"))
	branching := history.AddChat(b, history.ChatSpec{Workspace: checkout, ParentID: repo.ID})
	history.RequestBranchOut(b, branching, checkout, "feature/cut")
	moving := history.AddChat(b, history.ChatSpec{Workspace: checkout, ParentID: repo.ID})
	history.RequestMove(b, moving, checkout, target)
	moved := history.AddChat(b, history.ChatSpec{Workspace: checkout, ParentID: repo.ID})
	history.CompleteMove(b, moved, checkout, target)

	host := history.AddChat(b, history.ChatSpec{Workspace: checkout, ParentID: repo.ID})
	spec := addProvisioned(project, repo, "feature/under-chat")
	spec.NodeParent = host.ID
	addBranch(b, spec)
}

func addOrphans(
	b *draft.Builder,
	project legacy.Project,
	repo legacy.Repository,
	checkout legacy.Workspace,
) {
	missingNode := b.ID("missing")
	spec := addProvisioned(project, repo, "feature/orphan")
	spec.NodeParent = missingNode
	addBranch(b, spec)
	history.AddChat(b, history.ChatSpec{Workspace: checkout, ParentID: missingNode})
	unknown := b.ID("unknown")
	b.TreeFor(project.ID).Nodes[unknown] = tree.Node{ID: unknown, Kind: tree.NodeKind("widget"), Order: b.Order("")}
}
