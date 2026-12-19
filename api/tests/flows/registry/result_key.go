package registry

import (
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

type resultKey struct {
	id       scenario.ID
	platform Platform
	surface  scenario.Surface
	variant  scenario.Variant
}
