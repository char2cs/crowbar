package workspace

import (
	"context"
)

type Records interface {
	Projects(ctx context.Context) ([]Project, error)
	Workspaces(ctx context.Context) ([]Workspace, error)
	Repos(ctx context.Context) ([]Repository, error)
}
