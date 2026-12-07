package migration

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type LegacyRecords interface {
	Projects(ctx context.Context) ([]domain.Project, error)
	Workspaces(ctx context.Context) ([]domain.Workspace, error)
	Repos(ctx context.Context) ([]domain.Repository, error)
}
