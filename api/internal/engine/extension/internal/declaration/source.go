package declaration

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Source interface {
	EventSchema(
		id extension.ID,
		name string,
	) (
		schema json.RawMessage,
		declared bool,
	)

	OwnsPanel(
		id extension.ID,
		panel string,
	) bool
}
