package row

type Folder struct {
	ID     string
	Key    string
	Parent string
	Kind   Kind
	Root   string
	Path   string
	Branch string
	Locked bool
	Busy   bool
}

func (f Folder) Pollable() bool {
	placed := f.Path != "" && f.Branch != ""
	return placed && f.Kind == KindWorktree
}
