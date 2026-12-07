package idempotency

import (
	"strconv"

	"github.com/char2cs/crowbar/api/internal/domain"
)

const (
	writeNamespace = "write"
	callNamespace  = "call"
	separator      = "/"
)

type WriteKey struct {
	Call    domain.IdempotencyKey
	Import  string
	Ordinal int
}

func (k WriteKey) recordKey() string {
	return writeNamespace + separator + k.Call.String() + separator + k.Import + separator + strconv.Itoa(k.Ordinal)
}
