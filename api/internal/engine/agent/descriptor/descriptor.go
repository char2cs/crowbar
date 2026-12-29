package descriptor

import (
	"github.com/char2cs/crowbar/api/internal/core/svgicon"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/registry"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/rule/text"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/coerce"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/expr"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec/inject"
)

var (
	ErrUnknown = registry.ErrUnknown
	ErrInvalid = text.ErrInvalidDescriptor
)

func New(homeDir string) Registry {
	return registry.New(homeDir, embedded, svgicon.NewValidator())
}

func InstallableID(id string) bool {
	return registry.InstallableID(id)
}

func CloneSteps(steps []InjectStep) []InjectStep {
	return inject.CloneSteps(steps)
}

func Paths(paths ...string) Expr {
	return expr.Paths(paths...)
}

func OfferName(offer any) string {
	return coerce.OfferName(offer)
}
