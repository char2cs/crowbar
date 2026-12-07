package migration

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/tree"
)

func (b *corpusBuilder) addCheckoutThreads(
	project domain.Project,
	repo domain.Repository,
	checkout domain.Workspace,
) {
	first := b.addChat(corpusChatSpec{Workspace: checkout, ParentID: repo.ID})
	b.addChat(corpusChatSpec{Workspace: checkout, ParentID: first.ID})
	b.addChat(corpusChatSpec{Workspace: checkout, ParentID: repo.ID, Attachment: true})
	b.addChat(corpusChatSpec{Workspace: checkout, ParentID: repo.ID, Relay: true, Provider: "hermes"})
	b.addTerminalThread(project, repo, checkout)

	folder := b.addRepoFolder(project, repo, "Scratch", repo.ID)
	b.addChat(corpusChatSpec{Workspace: checkout, ParentID: folder})

	target, _ := b.addBranch(b.addProvisioned(project, repo, "feature/target"))
	branching := b.addChat(corpusChatSpec{Workspace: checkout, ParentID: repo.ID})
	b.requestBranchOut(branching, checkout, "feature/cut")
	moving := b.addChat(corpusChatSpec{Workspace: checkout, ParentID: repo.ID})
	b.requestMove(moving, checkout, target)
	moved := b.addChat(corpusChatSpec{Workspace: checkout, ParentID: repo.ID})
	b.completeMove(moved, checkout, target)

	host := b.addChat(corpusChatSpec{Workspace: checkout, ParentID: repo.ID})
	spec := b.addProvisioned(project, repo, "feature/under-chat")
	spec.NodeParent = host.ID
	b.addBranch(spec)
}

func (b *corpusBuilder) addOrphans(
	project domain.Project,
	repo domain.Repository,
	checkout domain.Workspace,
) {
	missingNode := b.id("missing")
	spec := b.addProvisioned(project, repo, "feature/orphan")
	spec.NodeParent = missingNode
	b.addBranch(spec)
	b.addChat(corpusChatSpec{Workspace: checkout, ParentID: missingNode})
	unknown := b.id("unknown")
	b.treeFor(project.ID).Nodes[unknown] = tree.Node{ID: unknown, Kind: tree.Kind("widget"), Order: b.order("")}
}
