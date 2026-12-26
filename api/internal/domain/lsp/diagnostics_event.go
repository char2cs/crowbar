package lsp

type DiagnosticsEvent struct {
	WsID        string       `json:"wsId"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}
