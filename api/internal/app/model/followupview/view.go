package followupview

const (
	OpenIDETab    = "open-ide-tab"
	OpenThread    = "open-thread"
	EnterFolder   = "enter-folder"
	RevealFolder  = "reveal-folder"
	ShowPanel     = "show-panel"
	OpenNewThread = "open-new-thread"
	Attach        = "attach"
	OpenFile      = "open-file"
)

type View struct {
	Kind           string      `json:"kind"`
	Tab            string      `json:"tab,omitempty"`
	Params         []ParamView `json:"params,omitempty"`
	Thread         string      `json:"thread,omitempty"`
	Folder         string      `json:"folder,omitempty"`
	Panel          string      `json:"panel,omitempty"`
	Parent         string      `json:"parent,omitempty"`
	Mode           string      `json:"mode,omitempty"`
	AttachmentType string      `json:"attachmentType,omitempty"`
	Blob           string      `json:"blob,omitempty"`
	Path           string      `json:"path,omitempty"`
}
