package log

import (
	"go.bytecodealliance.org/cm"

	witlog "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/log"
)

type Imports struct {
	Write func(
		level witlog.Level,
		msg string,
	)
	Status func(lines cm.List[cm.Tuple[witlog.Tone, string]])
}
