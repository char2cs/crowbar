package output

import "errors"

var (
	ErrEnough   = errors.New("enough output was read")
	ErrTooLarge = errors.New("the output is too large to read")
)
