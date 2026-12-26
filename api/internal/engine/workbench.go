package engine

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/workbench/browser"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/file"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/search"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/terminal"
)

type Workbench struct {
	File     *file.Engine
	Search   *search.Engine
	Terminal *terminal.Engine
	Browser  browser.Bridge
	LSP      *lsp.Root
}

func (w Workbench) Close(
	ctx context.Context,
) {
	if w.Terminal != nil {
		w.Terminal.Shutdown(ctx)
	}
	if w.LSP != nil {
		w.LSP.Shutdown(ctx)
	}
	if w.File != nil {
		w.File.Close()
	}
}
