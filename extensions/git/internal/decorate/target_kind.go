package decorate

type TargetKind string

const (
	TargetFolder TargetKind = "folder"
	TargetThread TargetKind = "thread"
	TargetFile   TargetKind = "file"
)
