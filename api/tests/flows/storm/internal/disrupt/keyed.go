package disrupt

import (
	"github.com/char2cs/crowbar/api/tests/flows/binding"
)

type Keyed struct {
	Request binding.Request
	Key     string
}
