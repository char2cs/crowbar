package lock

type ConstraintRefusedError struct {
	Reason string
}

func (e ConstraintRefusedError) Error() string {
	return "lock: constraint refused: " + e.Reason
}
