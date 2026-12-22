package migration

import (
	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/operation"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func addOperations(
	b *corpusBuilder,
) {
	if len(b.world.workspaces) == 0 {
		return
	}
	ws := b.world.workspaces[len(b.world.workspaces)-1]
	failed := []string{operation.GitPush, operation.BranchImport, "workspace.retry_provision"}
	for _, kind := range failed {
		addOperation(b, ws, kind, operation.Failed)
	}
	addOperation(b, ws, operation.GitFetch, operation.Succeeded)
	addOperation(b, ws, operation.WorkspaceSync, operation.Running)
	addOperation(b, ws, operation.GitPull, operation.Accepted)
}

func addOperation(
	b *corpusBuilder,
	ws legacy.Workspace,
	kind string,
	state string,
) {
	ref := operation.EntityRef{Kind: operation.EntityWorkspace, ID: ws.ID}
	created := b.clock()
	op := operation.Operation{
		ID:        b.id("operation"),
		Kind:      kind,
		Subject:   ref,
		ProjectID: ws.ProjectID,
		Label:     kind + " " + ws.Branch,
		State:     state,
		Items:     []operation.Item{{Ref: ref, Label: ws.Branch, State: state}},
		Version:   1,
		CreatedAt: created,
		UpdatedAt: b.clock(),
	}
	if state == operation.Failed {
		op.Error = &problem.Problem{Code: problem.Conflict, Message: kind + " failed"}
		op.Items[0].Error = op.Error
	}
	b.world.operations = append(b.world.operations, op)
}
