package model

type ContributionOpens struct {
	Modal     string                 `json:"modal"`
	OnClose   string                 `json:"onClose"`
	When      string                 `json:"when"`
	NewThread *ContributionNewThread `json:"newThread,omitempty"`
	IDETab    string                 `json:"ideTab"`
	Sidebar   string                 `json:"sidebar"`
}
