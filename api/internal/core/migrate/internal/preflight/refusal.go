package preflight

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/halt"
)

type Refusal struct {
	Reason  halt.Reason
	Message string
}
