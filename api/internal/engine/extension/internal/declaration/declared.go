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

	Draws(
		owner extension.ID,
		surface string,
	) bool

	Names(
		owner extension.ID,
		name string,
	) bool

	Constrains(
		owner extension.ID,
		op string,
	) bool

	Takes(
		owner extension.ID,
		event string,
	) bool
}
