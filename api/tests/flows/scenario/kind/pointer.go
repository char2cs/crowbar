package kind

import "errors"

const PointerPrefix = "/"

var ErrBadPointer = errors.New("scenario: capture needs a JSON pointer starting with a slash")
