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

	Draws(
		id extension.ID,
		surface string,
	) bool

	Names(
		id extension.ID,
		name string,
	) bool

	Constrains(
		id extension.ID,
		op string,
	) bool

	Takes(
		id extension.ID,
		event string,
	) bool
}
