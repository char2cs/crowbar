package contract

import "github.com/char2cs/crowbar/api/internal/domain"

type KeyedKey struct {
	Call    domain.IdempotencyKey
	Import  string
	Ordinal int
}
