package model

type ContributionSetting struct {
	Key         string `json:"key"`
	Section     string `json:"section"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Type        string `json:"type"`
	Default     any    `json:"default"`
	Scope       string `json:"scope"`
}
