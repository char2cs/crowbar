package contract

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain"
)

type EventsSchemas interface {
	Schema(
		owner domain.ExtensionID,
		name string,
	) (
		schema json.RawMessage,
		declared bool,
	)
}
