package log

import (
	"go.bytecodealliance.org/cm"

	witlog "github.com/char2cs/crowbar/extensions/guest/bindings/crowbar/extension/log"
)

type Imports struct {
	Write func(
		level witlog.Level,
		msg string,
	)
	Facts func(
		title string,
		rows cm.List[witlog.Fact],
	)
}
