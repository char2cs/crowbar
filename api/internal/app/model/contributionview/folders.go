package contributionview

type Folders struct {
	Owner       bool         `json:"owner"`
	Rename      string       `json:"rename"`
	Icon        string       `json:"icon"`
	IconSources []IconSource `json:"iconSources"`
	Remove      string       `json:"remove"`
}
