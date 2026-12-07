package convert

const (
	lspSeverityWarning = 2
	lspSeverityInfo    = 3
	lspSeverityHint    = 4
)

func SeverityFromLSP(
	severity int,
) string {
	switch severity {
	case lspSeverityWarning:
		return "warning"
	case lspSeverityInfo:
		return "info"
	case lspSeverityHint:
		return "hint"
	default:
		return "error"
	}
}
