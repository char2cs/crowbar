package handofffix

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
)

type staticRecords struct {
	repos      []legacy.Repository
	workspaces []legacy.Workspace
}

func (r staticRecords) Projects(
	context.Context,
) (
	[]legacy.Project,
	error,
) {
	return nil, nil
}

func (r staticRecords) Workspaces(
	context.Context,
) (
	[]legacy.Workspace,
	error,
) {
	return r.workspaces, nil
}

func (r staticRecords) Repos(
	context.Context,
) (
	[]legacy.Repository,
	error,
) {
	return r.repos, nil
}
