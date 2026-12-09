package decorate

type Checkout struct {
	Space   string
	Folder  string
	Path    string
	Place   Place
	Added   int
	Deleted int
	Pull    Pull
	Entries []Entry
}
