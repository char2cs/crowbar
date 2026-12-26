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

// detach copies the outline's text out of the patch, which is large and would
// otherwise be walked by TinyGo's collector for each of these.
func (f *FileOutline) detach() {
	f.Path, f.OldPath = strings.Clone(f.Path), strings.Clone(f.OldPath)
	f.OldMode, f.NewMode = strings.Clone(f.OldMode), strings.Clone(f.NewMode)
}
