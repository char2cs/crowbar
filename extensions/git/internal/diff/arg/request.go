package arg

import "github.com/char2cs/crowbar/extensions/git/internal/diff/scan"

const (
	ViewFiles      = "files"
	ViewFile       = "file"
	ViewPatch      = "patch"
	ViewExcerpt    = "excerpt"
	ViewSides      = "sides"
	ViewImages     = "images"
	UnknownViewFmt = "unknown view: %s"
)

type Request struct {
	Commit      string        `json:"commit"`
	Uncommitted bool          `json:"uncommitted"`
	View        string        `json:"view"`
	From        scan.Position `json:"from"`
	Path        string        `json:"path"`
	OldPath     string        `json:"oldPath"`
	MaxLines    int           `json:"maxLines"`
	Limit       int           `json:"limit"`
	Skip        int           `json:"skip"`
	Side        string        `json:"side"`
	Offset      int           `json:"offset"`
	StartLine   int           `json:"startLine"`
	Line        int           `json:"line"`
}
