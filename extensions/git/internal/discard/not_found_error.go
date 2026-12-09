package discard

type NotFoundError struct {
	Key string
}

func (e NotFoundError) Error() string {
	return "discard: no such row: " + e.Key
}
