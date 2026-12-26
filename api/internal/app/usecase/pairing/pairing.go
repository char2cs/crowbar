package pairing

import (
	"errors"

	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing/internal/code"
)

var (
	ErrNoCode         = code.ErrNoCode
	ErrBadCode        = code.ErrBadCode
	ErrCodeExpired    = code.ErrCodeExpired
	ErrClientNotFound = errors.New("pairing: client not found")
)
