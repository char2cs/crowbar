package endpoint

import (
	"github.com/char2cs/crowbar/api/tests/flows/binding"
	"github.com/char2cs/crowbar/api/tests/flows/engine"
)

type Resolver interface {
	Resolve(version engine.APIVersion, action string, args map[string]any) (binding.Request, error)
}
