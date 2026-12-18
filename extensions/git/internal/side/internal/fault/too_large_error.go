package fault

type TooLargeError struct {
	Path string
}

func (e TooLargeError) Error() string {
	return "side: " + e.Path + ": file side too large"
}
