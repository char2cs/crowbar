package operation

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type Item struct {
	ID    string           `json:"id"`
	Label string           `json:"label"`
	State State            `json:"state"`
	Error *problem.Problem `json:"error,omitempty"`
}
