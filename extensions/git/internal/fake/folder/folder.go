package folder

type Folder struct {
	Spec     FolderSpec
	ID       string
	Rev      uint64
	Detached bool
}
