package migration

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
)

type legacyOperationItem struct {
	Ref   legacyEntityRef  `json:"ref"`
	Label string           `json:"label"`
	State string           `json:"state"`
	Error *problem.Problem `json:"error,omitempty"`
}
