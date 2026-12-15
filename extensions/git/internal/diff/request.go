package diff

const (
	viewFiles      = "files"
	viewOutline    = "outline"
	viewPatch      = "patch"
	viewSides      = "sides"
	unknownViewFmt = "unknown view: %s"
)

type request struct {
	Commit   string `json:"commit"`
	View     string `json:"view"`
	Path     string `json:"path"`
	OldPath  string `json:"oldPath"`
	MaxLines int    `json:"maxLines"`
	Limit    int    `json:"limit"`
	Skip     int    `json:"skip"`
}
