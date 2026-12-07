package decoration

type TargetKind string

const (
	TargetFolder TargetKind = "folder"
	TargetThread TargetKind = "thread"
	TargetSpace  TargetKind = "space"
	TargetFile   TargetKind = "file"
	TargetPanel  TargetKind = "panel"
)

func (k TargetKind) known() bool {
	switch k {
	case TargetFolder, TargetThread, TargetSpace, TargetFile, TargetPanel:
		return true
	}
	return false
}

func (k TargetKind) class() Class {
	if k == TargetFile {
		return ClassFile
	}
	return ClassRow
}
