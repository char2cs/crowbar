package diff

type InvalidError struct {
	Reason string
}

func (e InvalidError) Error() string {
	return "diff: " + e.Reason
}
