package scan

import "strings"

type FileOutline struct {
	Path      string      `json:"path"`
	OldPath   string      `json:"oldPath,omitempty"`
	Hunks     []HunkShape `json:"hunks"`
	IsPartial bool        `json:"isPartial"`
	IsBinary  bool        `json:"isBinary"`
	OldMode   string      `json:"oldMode,omitempty"`
	NewMode   string      `json:"newMode,omitempty"`
}

func (f *FileOutline) detach() {
	f.Path, f.OldPath = strings.Clone(f.Path), strings.Clone(f.OldPath)
	f.OldMode, f.NewMode = strings.Clone(f.OldMode), strings.Clone(f.NewMode)
}
