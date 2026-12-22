package inbound

import (
	"github.com/char2cs/crowbar/api/internal/domain/lsp"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/fileuri"
	"github.com/char2cs/crowbar/api/internal/engine/workbench/lsp/internal/convert/wire"
)

func DiagnosticFromLSP(
	uri string,
	raw wire.Diagnostic,
) lsp.Diagnostic {
	return lsp.Diagnostic{
		FilePath: fileuri.PathFromURI(uri),
		Range:    rangeFromLSP(raw.Range),
		Severity: SeverityFromLSP(raw.Severity),
		Message:  raw.Message,
		Source:   raw.Source,
		Code:     raw.Code,
	}
}
