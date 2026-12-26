package fault

type InvalidError struct {
	Reason string
}

func (e InvalidError) Error() string {
	return "side: " + e.Reason
}
