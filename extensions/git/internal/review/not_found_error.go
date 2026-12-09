package review

type NotFoundError struct {
	ID string
}

func (e NotFoundError) Error() string {
	return "review thread not found: " + e.ID
}
