package declaration

import (
	"encoding/json"

	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type Declared struct {
	Schemas interface {
		Schema(
			owner extension.ID,
			name string,
		) (
			schema json.RawMessage,
			declared bool,
		)
	}
	Panels interface {
		Owns(
			owner extension.ID,
			panel string,
		) bool
	}
}

func New(
	source Source,
) Declared {
	held := registryDeclared{source: source}
	return Declared{Schemas: held, Panels: held}
}
