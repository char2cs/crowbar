package storm

import (
	"github.com/char2cs/crowbar/api/tests/flows/client"
)

type Env struct {
	Caller   Caller
	Resolver Resolver
	NewDir   func() (string, error)
	Home     string
	Endpoint func() (client.Endpoint, error)
}
