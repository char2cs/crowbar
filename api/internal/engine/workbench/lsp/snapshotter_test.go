package lsp_test

import (
	"github.com/char2cs/crowbar/api/internal/api/stream"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp"
)

var _ stream.SourceLspDiagnostics = lsp.Engine(nil)
