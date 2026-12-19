package moveplan

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacymove"
	"github.com/char2cs/crowbar/api/internal/domain/thread"
)

type Pending struct {
	Thread thread.ID
	Move   legacymove.Decoded
}
