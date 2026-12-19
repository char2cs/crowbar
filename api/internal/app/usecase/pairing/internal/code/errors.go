package code

import "errors"

var (
	ErrNoCode      = errors.New("pairing: no code outstanding")
	ErrBadCode     = errors.New("pairing: code does not match")
	ErrCodeExpired = errors.New("pairing: code expired")
)
