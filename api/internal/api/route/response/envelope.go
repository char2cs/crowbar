package response

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type Envelope struct {
	Success bool         `json:"success"`
	Error   string       `json:"error,omitempty"`
	Code    problem.Code `json:"code,omitempty"`
	Data    any          `json:"data,omitempty"`
}
