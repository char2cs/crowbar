package model

type ContributionFolders struct {
	Owner       bool                     `json:"owner"`
	Rename      string                   `json:"rename"`
	Icon        string                   `json:"icon"`
	IconSources []ContributionIconSource `json:"iconSources"`
	Remove      string                   `json:"remove"`
}
