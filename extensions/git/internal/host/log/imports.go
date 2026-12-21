package log

import (
	witlog "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/log"
)

type Imports struct {
	Write func(
		level witlog.Level,
		msg string,
	)
}
