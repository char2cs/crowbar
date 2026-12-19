package variant

import (
	"github.com/char2cs/crowbar/api/tests/flows/scenario"
)

type destination struct {
	host    string
	as      scenario.StepAs
	capture map[string]string
}
