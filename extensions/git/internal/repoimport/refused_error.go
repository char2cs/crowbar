package repoimport

type RefusedError struct {
	Reason string
}

func (e RefusedError) Error() string {
	return e.Reason
}
