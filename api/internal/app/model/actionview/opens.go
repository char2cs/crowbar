package actionview

type Opens struct {
	Modal     string     `json:"modal"`
	OnClose   string     `json:"onClose"`
	When      string     `json:"when"`
	NewThread *NewThread `json:"newThread,omitempty"`
	IDETab    string     `json:"ideTab"`
	Sidebar   string     `json:"sidebar"`
	Command   string     `json:"command,omitempty"`
}
