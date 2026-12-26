package probe

import (
	"context"

	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/live"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/conform/providerport"
	"github.com/char2cs/crowbar/api/internal/engine/agent/descriptor/internal/spec"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/model/template"
)

type Host interface {
	Options() live.Options
	Descriptor() *spec.Descriptor
	Runtime() providerport.Runtime
	Scratch() string
	Cwd() string
	TemplateCtx(tmp string) template.Values
	RunCLI(ctx context.Context, args ...string) (string, error)
}
