package discard

type RefusedError struct {
	Key    string
	Reason string
}

func (e RefusedError) Error() string {
	return "discard: " + e.Key + ": " + e.Reason
}
