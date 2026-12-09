package review

type InvalidError struct {
	Reason string
}

func (e InvalidError) Error() string {
	return "review: " + e.Reason
}
