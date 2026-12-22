package corpus

import (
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
	first := addChat(b, corpusChatSpec{Workspace: checkout, ParentID: repo.ID})
	addChat(b, corpusChatSpec{Workspace: checkout, ParentID: first.ID})
	addChat(b, corpusChatSpec{Workspace: checkout, ParentID: repo.ID, Attachment: true})
	addChat(b, corpusChatSpec{Workspace: checkout, ParentID: repo.ID, Relay: true, Provider: "hermes"})
	addTerminalThread(b, project, repo, checkout)

	folder := addRepoFolder(b, project, repo, "Scratch", repo.ID)
	addChat(b, corpusChatSpec{Workspace: checkout, ParentID: folder})

	target, _ := addBranch(b, addProvisioned(project, repo, "feature/target"))
	branching := addChat(b, corpusChatSpec{Workspace: checkout, ParentID: repo.ID})
	requestBranchOut(b, branching, checkout, "feature/cut")
	moving := addChat(b, corpusChatSpec{Workspace: checkout, ParentID: repo.ID})
	requestMove(b, moving, checkout, target)
	moved := addChat(b, corpusChatSpec{Workspace: checkout, ParentID: repo.ID})
	completeMove(b, moved, checkout, target)

	host := addChat(b, corpusChatSpec{Workspace: checkout, ParentID: repo.ID})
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
	addChat(b, corpusChatSpec{Workspace: checkout, ParentID: missingNode})
	unknown := b.ID("unknown")
	b.TreeFor(project.ID).Nodes[unknown] = tree.Node{ID: unknown, Kind: tree.NodeKind("widget"), Order: b.Order("")}
}
