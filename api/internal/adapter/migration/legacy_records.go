package migration

import (
	"context"
)

type LegacyRecords interface {
	Projects(ctx context.Context) ([]legacyProject, error)
	Workspaces(ctx context.Context) ([]legacyWorkspace, error)
	Repos(ctx context.Context) ([]legacyRepository, error)
}
