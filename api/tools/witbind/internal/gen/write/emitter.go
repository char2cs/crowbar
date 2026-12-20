package write

import (
	"fmt"
	"strings"

	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/entry"
	"github.com/char2cs/crowbar/api/tools/witbind/internal/gen/text"
)

type Emitter struct {
	buf strings.Builder
}

func (w *Emitter) Emitf(
	format string,
	args ...any,
) {
	fmt.Fprintf(&w.buf, format, args...)
}

func (w *Emitter) Raw(source string) {
	w.buf.WriteString(source)
}

func (w *Emitter) Function(
	signature string,
	e *entry.Entry,
	body string,
) {
	w.Emitf(signature, e.Key, e.Go)
	w.Raw(body)
	w.Raw(text.FuncEnd)
}

func (w *Emitter) String() string {
	return w.buf.String()
}
