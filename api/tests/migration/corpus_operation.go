package migration

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

func addOperations(
	b *corpusBuilder,
) {
	if len(b.world.workspaces) == 0 {
		return
	}
	ws := b.world.workspaces[len(b.world.workspaces)-1]
	failed := []string{legacyOpGitPush, legacyOpBranchImport, "workspace.retry_provision"}
	for _, kind := range failed {
		addOperation(b, ws, kind, legacyOpFailed)
	}
	addOperation(b, ws, legacyOpGitFetch, legacyOpSucceeded)
	addOperation(b, ws, legacyOpWorkspaceSync, legacyOpRunning)
	addOperation(b, ws, legacyOpGitPull, legacyOpAccepted)
}

func addOperation(
	b *corpusBuilder,
	ws legacyWorkspace,
	kind string,
	state string,
) {
	ref := legacyEntityRef{Kind: legacyEntityWorkspace, ID: ws.ID}
	created := b.clock()
	op := legacyOperation{
		ID:        b.id("operation"),
		Kind:      kind,
		Subject:   ref,
		ProjectID: ws.ProjectID,
		Label:     kind + " " + ws.Branch,
		State:     state,
		Items:     []legacyOperationItem{{Ref: ref, Label: ws.Branch, State: state}},
		Version:   1,
		CreatedAt: created,
		UpdatedAt: b.clock(),
	}
	if state == legacyOpFailed {
		op.Error = &problem.Problem{Code: problem.Conflict, Message: kind + " failed"}
		op.Items[0].Error = op.Error
	}
	b.world.operations = append(b.world.operations, op)
}
