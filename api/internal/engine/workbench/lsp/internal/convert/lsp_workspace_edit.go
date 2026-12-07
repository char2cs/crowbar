package convert

type LSPWorkspaceEdit struct {
	Changes map[string][]LSPTextEdit `json:"changes"`
}
