package review

type AnnounceError struct {
	Err error
}

func (e AnnounceError) Error() string {
	return "review: announce: " + e.Err.Error()
}

func (e AnnounceError) Unwrap() error {
	return e.Err
}
