package integrate

type Folder struct {
	Key    string
	Parent string
	Kind   Kind
	Root   string
	Path   string
	Branch string
	Locked bool
	Busy   bool
}
