package lsp

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/host"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/manager"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/server"
)

type Root = host.Host[*server.Session]

func New(
	emitter Emitter,
	overrides map[string]registry.ServerSpec,
) *Root {
	reg := registry.New(overrides)
	return host.New(emitter, reg, manager.New(reg, spawnProcess, exec.LookPath))
}

func spawnProcess(
	ctx context.Context,
	spec registry.ServerSpec,
	worktreePath string,
) (
	srv *server.Session,
	err error,
) {
	srv, err = server.New(ctx, spec.Command, spec.Args, worktreePath, spec.InitializationOptions)
	if err != nil {
		return nil, fmt.Errorf("lsp: spawn %s: %w", spec.Command, err)
	}
	return srv, nil
}
