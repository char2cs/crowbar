package lsp

type ServerStatus struct {
	LanguageID string      `json:"languageId,omitempty"`
	Command    string      `json:"command,omitempty"`
	State      ServerState `json:"state"`
}
