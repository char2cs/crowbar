package registry

import (
	"github.com/char2cs/crowbar/api/tests/flows/registry/entry"
	"github.com/char2cs/crowbar/api/tests/flows/registry/result"
)

type Report struct {
	Overall      result.Tally
	Areas        map[string]result.Tally
	Destinations map[entry.Destination]result.Tally
}
