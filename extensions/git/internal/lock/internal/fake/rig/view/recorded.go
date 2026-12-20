package view

import (
	"github.com/char2cs/crowbar/extensions/git/internal/fake/constraint"
)

type Recorded interface {
	Rules() []constraint.Constraint
	Stored() string
}
