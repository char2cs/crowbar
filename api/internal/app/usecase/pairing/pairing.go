package pairing

import (
	"errors"
	"time"
)

var (
	ErrNoCode         = errors.New("pairing: no code outstanding")
	ErrBadCode        = errors.New("pairing: code does not match")
	ErrCodeExpired    = errors.New("pairing: code expired")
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
