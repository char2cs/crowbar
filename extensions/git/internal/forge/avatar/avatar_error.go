package avatar

type AvatarError struct {
	URL    string
	Reason string
	Err    error
}

func (e *AvatarError) Error() string {
	message := "avatar: " + e.Reason + ": " + e.URL
	if e.Err != nil {
		return message + ": " + e.Err.Error()
	}
	return message
}

func (e *AvatarError) Unwrap() error {
	return e.Err
}
