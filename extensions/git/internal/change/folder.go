package change

type Folder struct {
	Key     string
	Kind    Kind
	Path    string
	Branch  string
	Locked  bool
	Merging bool
}
