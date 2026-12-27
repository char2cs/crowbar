package eventhost

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type EventsDeclared interface {
	Schema(
		owner extension.ID,
		name string,
	) (
		schema json.RawMessage,
		declared bool,
	)

	Takes(
		owner extension.ID,
		event string,
	) bool
}
