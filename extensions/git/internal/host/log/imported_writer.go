package log

import (
	witlog "github.com/char2cs/crowbar/extensions/guest/bindings/crowbar/extension/log"
)

type importedWriter struct {
	imports Imports
}

func NewWriter(imports Imports) Writer {
	return importedWriter{imports: imports}
}

func (l importedWriter) Debug(message string) {
	l.imports.Write(witlog.LevelDebug, message)
}

func (l importedWriter) Warn(message string) {
	l.imports.Write(witlog.LevelWarn, message)
}
