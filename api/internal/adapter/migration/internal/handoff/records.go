package handoff

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy"
)

type Records interface {
	Workspaces(ctx context.Context) ([]legacy.Workspace, error)
	Repos(ctx context.Context) ([]legacy.Repository, error)
}
