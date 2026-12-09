package schedule

type DirtyTreeError struct {
	Cwd string
}

func (e DirtyTreeError) Error() string {
	return "working tree has local changes: " + e.Cwd
}
