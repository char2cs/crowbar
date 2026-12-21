package launch

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/domain/origin"
	"github.com/char2cs/crowbar/api/internal/domain/trace"
)

type Spec struct {
	Owner    extension.ID
	Template string
	Program  string
	Args     []string
	Dir      string
	Roots    []string
	Env      []string
	Stdin    []byte
	Timeout  time.Duration
	Origin   origin.Origin
	TraceID  trace.ID
}
