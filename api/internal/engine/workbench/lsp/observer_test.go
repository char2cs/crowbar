package lsp_test

import (
	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp"
)

var (
	_ stream.SourceLspDiagnostics = (*lsp.Root)(nil)
	_ lsp.Observer                = (*lsp.Root)(nil)
	_ lsp.Lifecycle               = (*lsp.Root)(nil)
)
