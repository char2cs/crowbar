package wacogo

import "errors"

var (
	ErrUnknownExport = errors.New("unknown guest export")
	ErrArgument      = errors.New("invalid call argument")
)
