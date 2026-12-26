package follow

type UpKind string

const (
	OpenIDETab    UpKind = "open-ide-tab"
	OpenThread    UpKind = "open-thread"
	EnterFolder   UpKind = "enter-folder"
	RevealFolder  UpKind = "reveal-folder"
	ShowPanel     UpKind = "show-panel"
	OpenNewThread UpKind = "open-new-thread"
	Attach        UpKind = "attach"
)
