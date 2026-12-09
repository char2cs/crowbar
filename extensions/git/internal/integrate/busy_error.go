package integrate

type BusyError struct {
	Key string
}

func (e BusyError) Error() string {
	return "Something in here is busy; try again when it is done: " + e.Key
}
