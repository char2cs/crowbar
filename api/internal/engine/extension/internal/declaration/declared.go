package declaration

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Declared interface {
	Schema(
		owner extension.ID,
		name string,
	) (
		schema json.RawMessage,
		declared bool,
	)

	Owns(
		owner extension.ID,
		panel string,
	) bool
}
