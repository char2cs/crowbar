package form

import (
	"github.com/char2cs/crowbar/extensions/git/internal/guest/choice"
)

type FieldKind struct {
	Type    FieldType
	Toggle  bool
	Options choice.OptionsSource
}
