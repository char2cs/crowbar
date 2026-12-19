package pairing

import (
	"errors"
	"time"

	"github.com/char2cs/crowbar/api/internal/app/usecase/pairing/internal/code"
)

var (
	ErrNoCode         = code.ErrNoCode
	ErrBadCode        = code.ErrBadCode
	ErrCodeExpired    = code.ErrCodeExpired
	ErrClientNotFound = errors.New("pairing: client not found")
)

const CodeTTL = 5 * time.Minute

func New(
	reader ClientReader,
	writer ClientWriter,
) (
	codes Codes,
	clients Clients,
) {
	u := &usecase{reader: reader, writer: writer}
	return u, u
}
