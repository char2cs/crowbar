package handofffix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/workspace"
)

type staticRecords struct {
	repos      []workspace.Repository
	workspaces []workspace.Workspace
}

func (r staticRecords) Projects(
	context.Context,
) (
	[]workspace.Project,
	error,
) {
	return nil, nil
}

func (r staticRecords) Workspaces(
	context.Context,
) (
	[]workspace.Workspace,
	error,
) {
	return r.workspaces, nil
}

func (r staticRecords) Repos(
	context.Context,
) (
	[]workspace.Repository,
	error,
) {
	return r.repos, nil
}
