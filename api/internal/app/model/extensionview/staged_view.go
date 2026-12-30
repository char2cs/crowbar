package extensionview

type StagedView struct {
	Version   string   `json:"version,omitempty"`
	Adds      []Add    `json:"adds,omitempty"`
	Tools     []Tool   `json:"tools,omitempty"`
	Grants    []string `json:"grants,omitempty"`
	Templates []string `json:"templates,omitempty"`
	Review    string   `json:"review,omitempty"`
}
