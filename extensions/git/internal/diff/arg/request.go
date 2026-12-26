package arg

const (
	ViewFiles      = "files"
	ViewOutline    = "outline"
	ViewPatch      = "patch"
	ViewSides      = "sides"
	ViewImages     = "images"
	UnknownViewFmt = "unknown view: %s"
)

type Request struct {
	Commit   string `json:"commit"`
	View     string `json:"view"`
	Path     string `json:"path"`
	OldPath  string `json:"oldPath"`
	MaxLines int    `json:"maxLines"`
	Limit    int    `json:"limit"`
	Skip     int    `json:"skip"`
	Side     string `json:"side"`
	Offset   int    `json:"offset"`
}
