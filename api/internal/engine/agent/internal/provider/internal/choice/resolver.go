package choice

import (
	"github.com/char2cs/crowbar/api/internal/domain/problem"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/choice/enabling"
	"github.com/char2cs/crowbar/api/internal/engine/agent/internal/provider/internal/choice/listing"
)

var ErrDisabled = problem.New(problem.InvalidArgument, "agent: provider disabled")

type Resolver struct {
	listing.Listing
	enabling.Enabling
}
