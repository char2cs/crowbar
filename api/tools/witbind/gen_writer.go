package witbind

import (
	"fmt"
	"strings"
)

type genWriter struct {
	buf strings.Builder
}

func (w *genWriter) emitf(
	format string,
	args ...any,
) {
	fmt.Fprintf(&w.buf, format, args...)
}

func (w *genWriter) raw(text string) {
	w.buf.WriteString(text)
}

func (w *genWriter) function(
	signature string,
	e *genEntry,
	body string,
) {
	w.emitf(signature, e.Key, e.Go)
	w.raw(body)
	w.raw(genFuncEnd)
}

func (w *genWriter) String() string {
	return w.buf.String()
}
