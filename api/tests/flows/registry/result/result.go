package result

import (
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

type Result struct {
	ID       kind.ID
	Platform Platform
	Surface  kind.Surface
	Variant  condition.Variant
	Passed   bool
}
