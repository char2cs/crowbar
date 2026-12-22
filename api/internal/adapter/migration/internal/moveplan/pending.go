package moveplan

import (
	"github.com/char2cs/crowbar/api/internal/adapter/store/legacy/movestate"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Pending struct {
	Thread thread.ID
	Move   movestate.Decoded
}
