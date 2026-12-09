package discard

type Folder struct {
	Key    string
	Label  string
	Parent string
	Kind   Kind
	Root   string
	Path   string
	Branch string
	Locked bool
	Busy   bool
}
