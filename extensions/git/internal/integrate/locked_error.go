package integrate

type LockedError struct {
	Reason string
}

func (e LockedError) Error() string {
	return e.Reason
}
