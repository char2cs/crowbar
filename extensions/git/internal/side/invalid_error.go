package side

type InvalidError struct {
	Reason string
}

func (e InvalidError) Error() string {
	return "side: " + e.Reason
}
