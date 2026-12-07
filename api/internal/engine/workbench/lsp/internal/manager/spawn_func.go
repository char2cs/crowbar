package manager

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
)

type SpawnFunc[S Server] func(
	ctx context.Context,
	spec registry.ServerSpec,
	worktreePath string,
) (S, error)
