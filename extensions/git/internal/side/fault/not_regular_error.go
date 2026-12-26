package fault

type NotRegularError struct {
	Path string
}

func (e NotRegularError) Error() string {
	return "side: " + e.Path + ": not a regular file"
}
