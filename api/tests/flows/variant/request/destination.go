package request

import (
	"github.com/char2cs/crowbar/api/tests/flows/scenario/script"
)

type Destination struct {
	Host    string
	As      script.StepAs
	Capture map[string]string
}
