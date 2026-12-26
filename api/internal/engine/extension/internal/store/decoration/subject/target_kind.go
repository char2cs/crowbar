package subject

type TargetKind string

const (
	TargetFolder TargetKind = "folder"
	TargetThread TargetKind = "thread"
	TargetSpace  TargetKind = "space"
	TargetFile   TargetKind = "file"
	TargetPanel  TargetKind = "panel"
)

func (k TargetKind) Known() bool {
	switch k {
	case TargetFolder, TargetThread, TargetSpace, TargetFile, TargetPanel:
		return true
	}
	return false
}

func (k TargetKind) Class() Class {
	if k == TargetFile {
		return ClassFile
	}
	return ClassRow
}
