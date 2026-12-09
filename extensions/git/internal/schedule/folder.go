package schedule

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
