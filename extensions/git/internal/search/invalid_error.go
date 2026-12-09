package search

type InvalidError struct {
	Reason string
}

func (e InvalidError) Error() string {
	return "search: " + e.Reason
}
