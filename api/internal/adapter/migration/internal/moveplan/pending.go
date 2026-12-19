package moveplan

import (
	"github.com/char2cs/crowbar/api/internal/adapter/migration/internal/legacymove"
	"github.com/char2cs/crowbar/api/internal/domain"
)

type Pending struct {
	Thread domain.ThreadID
	Move   legacymove.Decoded
}
