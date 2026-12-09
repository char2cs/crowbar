package lock

type RefusedError struct {
	Operation Operation
	Reason    string
}

func (e RefusedError) Error() string {
	return e.Reason
}
