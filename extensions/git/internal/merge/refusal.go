package merge

type refusal string

func (r refusal) Error() string {
	return string(r)
}

func (refusal) Unwrap() error {
	return ErrDirtyTree
}
