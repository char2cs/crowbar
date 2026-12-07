package process

import (
	"time"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type Spec struct {
	Owner    domain.ExtensionID
	Template string
	Program  string
	Args     []string
	Dir      string
	Roots    []string
	Env      []string
	Stdin    []byte
	Timeout  time.Duration
	Origin   domain.Origin
	TraceID  domain.TraceID
}
