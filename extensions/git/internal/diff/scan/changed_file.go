package scan

import "github.com/char2cs/crowbar/extensions/git/internal/diff/part"

type ChangedFile struct {
	Path      string      `json:"path"`
	OldPath   string      `json:"oldPath,omitempty"`
	Status    FileStatus  `json:"status"`
	Additions int         `json:"additions"`
	Deletions int         `json:"deletions"`
	Hunks     []HunkShape `json:"hunks"`
	Parts     []part.Part `json:"parts,omitempty"`
	IsPartial bool        `json:"isPartial"`
	IsBinary  bool        `json:"isBinary"`
	OldMode   string      `json:"oldMode,omitempty"`
	NewMode   string      `json:"newMode,omitempty"`
}
