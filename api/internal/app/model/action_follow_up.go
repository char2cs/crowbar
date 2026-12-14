package model

const (
	FollowUpOpenIDETab    = "open-ide-tab"
	FollowUpOpenThread    = "open-thread"
	FollowUpEnterFolder   = "enter-folder"
	FollowUpRevealFolder  = "reveal-folder"
	FollowUpShowPanel     = "show-panel"
	FollowUpOpenNewThread = "open-new-thread"
	FollowUpAttach        = "attach"
)

type ActionFollowUp struct {
	Kind           string                `json:"kind"`
	Tab            string                `json:"tab,omitempty"`
	Params         []ActionFollowUpParam `json:"params,omitempty"`
	Thread         string                `json:"thread,omitempty"`
	Folder         string                `json:"folder,omitempty"`
	Panel          string                `json:"panel,omitempty"`
	Parent         string                `json:"parent,omitempty"`
	Mode           string                `json:"mode,omitempty"`
	AttachmentType string                `json:"attachmentType,omitempty"`
	Blob           string                `json:"blob,omitempty"`
}
