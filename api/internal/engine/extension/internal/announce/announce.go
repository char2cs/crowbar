package announce

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
	"github.com/char2cs/crowbar/api/internal/engine/extension/internal/courier"
	"github.com/char2cs/crowbar/api/internal/engine/extension/port"
)

func New(
	identifiers port.Identifiers,
	holders ...Holder,
) Started {
	return &pendingStarts{
		identifiers: identifiers,
		holders:     holders,
		pending:     map[extension.ID]map[string]courier.Errand{},
	}
}
