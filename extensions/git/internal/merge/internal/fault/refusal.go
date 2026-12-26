package fault

type Refusal string

func (r Refusal) Error() string {
	return string(r)
}

func (Refusal) Unwrap() error {
	return ErrDirtyTree
}
