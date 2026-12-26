package scan

type FileOutline struct {
	Path      string      `json:"path"`
	OldPath   string      `json:"oldPath,omitempty"`
	Hunks     []HunkShape `json:"hunks"`
	IsPartial bool        `json:"isPartial"`
	IsBinary  bool        `json:"isBinary"`
	OldMode   string      `json:"oldMode,omitempty"`
	NewMode   string      `json:"newMode,omitempty"`
}
