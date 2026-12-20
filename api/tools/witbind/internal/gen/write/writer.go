package write

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/entry"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/text"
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

func (w *Writer) Raw(source string) {
	w.buf.WriteString(source)
}

func (w *Writer) Function(
	signature string,
	e *entry.Entry,
	body string,
) {
	w.Emitf(signature, e.Key, e.Go)
	w.Raw(body)
	w.Raw(text.FuncEnd)
}

func (w *Writer) String() string {
	return w.buf.String()
}
