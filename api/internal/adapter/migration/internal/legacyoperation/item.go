package legacyoperation

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type Item struct {
	Ref   EntityRef        `json:"ref"`
	Label string           `json:"label"`
	State string           `json:"state"`
	Error *problem.Problem `json:"error,omitempty"`
}
