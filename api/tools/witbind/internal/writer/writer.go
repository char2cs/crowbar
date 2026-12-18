package writer

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/collect"
)

type Writer struct {
	buf strings.Builder
}

func (w *Writer) Emitf(
	format string,
	args ...any,
) {
	fmt.Fprintf(&w.buf, format, args...)
}

func (w *Writer) Raw(text string) {
	w.buf.WriteString(text)
}

func (w *Writer) Function(
	signature string,
	e *collect.Entry,
	body string,
) {
	w.Emitf(signature, e.Key, e.Go)
	w.Raw(body)
	w.Raw(genFuncEnd)
}

func (w *Writer) String() string {
	return w.buf.String()
}
