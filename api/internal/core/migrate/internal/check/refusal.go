package check

import (
	"github.com/char2cs/crowbar/api/internal/core/migrate/internal/halt"
)

type Refusal struct {
	Reason  halt.Reason
	Message string
}
