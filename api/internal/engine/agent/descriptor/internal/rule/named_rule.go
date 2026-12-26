package rule

import (
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
)

type namedRule struct {
	name  string
	check func(d *spec.Descriptor) error
}

func (r namedRule) Name() string {
	return r.name
}

func (r namedRule) Check(d *spec.Descriptor) error {
	return r.check(d)
}
