package migration

import (
	"github.com/char2cs/crowbar/api/internal/domain"
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func (b *corpusBuilder) addOperations() {
	if len(b.world.workspaces) == 0 {
		return
	}
	ws := b.world.workspaces[len(b.world.workspaces)-1]
	failed := []domain.OperationKind{
		domain.OpGitPush,
		domain.OpBranchImport,
		domain.OpWorkspaceRetryProvision,
	}
	for _, kind := range failed {
		b.addOperation(ws, kind, domain.OpFailed)
	}
	b.addOperation(ws, domain.OpGitFetch, domain.OpSucceeded)
	b.addOperation(ws, domain.OpWorkspaceSync, domain.OpRunning)
	b.addOperation(ws, domain.OpGitPull, domain.OpAccepted)
}

func (b *corpusBuilder) addOperation(
	ws domain.Workspace,
	kind domain.OperationKind,
	state domain.OperationState,
) {
	ref := domain.EntityRef{Kind: domain.EntityWorkspace, ID: ws.ID}
	created := b.clock()
	op := domain.Operation{
		ID:        b.id("operation"),
		Kind:      kind,
		Subject:   ref,
		ProjectID: ws.ProjectID,
		Label:     string(kind) + " " + ws.Branch,
		State:     state,
		Items:     []domain.OperationItem{{Ref: ref, Label: ws.Branch, State: state}},
		Version:   1,
		CreatedAt: created,
		UpdatedAt: b.clock(),
	}
	if state == domain.OpFailed {
		op.Error = &problem.Problem{Code: problem.Conflict, Message: string(kind) + " failed"}
		op.Items[0].Error = op.Error
	}
	b.world.operations = append(b.world.operations, op)
}
