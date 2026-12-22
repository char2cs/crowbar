package decorationhost

import (
	"github.com/char2cs/crowbar/api/internal/domain/extension"
)

type DecorationsPanels interface {
	Owns(
		owner extension.ID,
		panel string,
	) bool
}
