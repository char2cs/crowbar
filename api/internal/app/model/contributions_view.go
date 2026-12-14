package model

type ContributionsView struct {
	Cursor     uint64                       `json:"cursor"`
	Extensions []ExtensionContributionsView `json:"extensions"`
}
