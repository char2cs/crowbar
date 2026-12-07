package convert

import "github.com/char2cs/crowbar/api/internal/domain/lsp"

func DiagnosticFromLSP(
	uri string,
	raw LSPDiagnostic,
) lsp.Diagnostic {
	return lsp.Diagnostic{
		FilePath: PathFromURI(uri),
		Range:    rangeFromLSP(raw.Range),
		Severity: SeverityFromLSP(raw.Severity),
		Message:  raw.Message,
		Source:   raw.Source,
		Code:     raw.Code,
	}
}
