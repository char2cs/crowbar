package registry

import (
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

type Result struct {
	ID       scenario.ID
	Platform Platform
	Surface  scenario.Surface
	Variant  scenario.Variant
	Passed   bool
}
