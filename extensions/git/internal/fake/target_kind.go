package fake

type TargetKind string

const (
	TargetFolder TargetKind = "folder"
	TargetThread TargetKind = "thread"
	TargetSpace  TargetKind = "space"
	TargetFile   TargetKind = "file"
	TargetPanel  TargetKind = "panel"
)
