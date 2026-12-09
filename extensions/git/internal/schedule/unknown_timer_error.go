package schedule

type UnknownTimerError struct {
	ID string
}

func (e UnknownTimerError) Error() string {
	return "no timer named " + e.ID
}
