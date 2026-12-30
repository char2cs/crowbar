package form

import (
	"github.com/char2cs/crowbar/extensions/guest/choice"
)

type FieldKind struct {
	Type    FieldType
	Toggle  bool
	Options choice.OptionsSource
}
