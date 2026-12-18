package result

import (
	"github.com/char2cs/crowbar/api/tests/flows/scenario/condition"
	"github.com/char2cs/crowbar/api/tests/flows/scenario/kind"
)

type ResultKey struct {
	Id       kind.ID
	Platform Platform
	Surface  kind.Surface
	Variant  condition.Variant
}
