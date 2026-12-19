package log

import (
	witlog "github.com/char2cs/crowbar/extensions/git/internal/bindings/crowbar/extension/log"
)

type Writer struct {
	imports Imports
}

func NewWriter(imports Imports) Writer {
	return Writer{imports: imports}
}

func (l Writer) Debug(message string) {
	l.imports.Write(witlog.LevelDebug, message)
}

func (l Writer) Warn(message string) {
	l.imports.Write(witlog.LevelWarn, message)
}
