package record

import (
	"github.com/char2cs/crowbar/api/tests/migration/corpus/internal/draft"

	"github.com/char2cs/crowbar/api/tests/migration/legacy"
	"github.com/char2cs/crowbar/api/tests/migration/legacy/operation"

	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func AddOperations(
	b *draft.Builder,
) {
	if len(b.World.Workspaces) == 0 {
		return
	}
	ws := b.World.Workspaces[len(b.World.Workspaces)-1]
	failed := []string{operation.GitPush, operation.BranchImport, "workspace.retry_provision"}
	for _, kind := range failed {
		addOperation(b, ws, kind, operation.Failed)
	}
	addOperation(b, ws, operation.GitFetch, operation.Succeeded)
	addOperation(b, ws, operation.WorkspaceSync, operation.Running)
	addOperation(b, ws, operation.GitPull, operation.Accepted)
}

func addOperation(
	b *draft.Builder,
	ws legacy.Workspace,
	kind string,
	state string,
) {
	ref := operation.EntityRef{Kind: operation.EntityWorkspace, ID: ws.ID}
	created := b.Clock()
	op := operation.Operation{
		ID:        b.ID("operation"),
		Kind:      kind,
		Subject:   ref,
		ProjectID: ws.ProjectID,
		Label:     kind + " " + ws.Branch,
		State:     state,
		Items:     []operation.Item{{Ref: ref, Label: ws.Branch, State: state}},
		Version:   1,
		CreatedAt: created,
		UpdatedAt: b.Clock(),
	}
	if state == operation.Failed {
		op.Error = &problem.Problem{Code: problem.Conflict, Message: kind + " failed"}
		op.Items[0].Error = op.Error
	}
	b.World.Operations = append(b.World.Operations, op)
}
