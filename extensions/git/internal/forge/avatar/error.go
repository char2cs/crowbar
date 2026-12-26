package avatar

type Error struct {
	URL    string
	Reason string
	Err    error
}

func (e *Error) Error() string {
	message := "avatar: " + e.Reason + ": " + e.URL
	if e.Err != nil {
		return message + ": " + e.Err.Error()
	}
	return message
}

func (e *Error) Unwrap() error {
	return e.Err
}
